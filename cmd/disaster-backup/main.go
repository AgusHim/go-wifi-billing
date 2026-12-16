// disaster-backup creates a PostgreSQL SQL dump and sends it to a Telegram chat.
package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Agushim/go_wifi_billing/db"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dsn, err := db.PostgresURLFromEnv()
	if err != nil {
		return err
	}
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	chatID := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))
	if dsn == "" || token == "" || chatID == "" {
		return errors.New("konfigurasi PostgreSQL, TELEGRAM_BOT_TOKEN, dan TELEGRAM_CHAT_ID wajib diisi")
	}
	dir := os.Getenv("BACKUP_DIR")
	if dir == "" {
		dir = "backups"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("membuat direktori backup: %w", err)
	}
	path, err := dumpSQL(ctx, dsn, dir)
	if err != nil {
		return err
	}
	log.Printf("backup SQL tersimpan: %s", path)
	if err := sendDocument(ctx, http.DefaultClient, token, chatID, path); err != nil {
		return fmt.Errorf("backup tersimpan di %s, tetapi pengiriman Telegram gagal: %w", path, err)
	}
	log.Printf("backup terkirim ke Telegram: %s", filepath.Base(path))
	return nil
}

func dumpSQL(ctx context.Context, dsn, dir string) (string, error) {
	publicDSN, password, err := splitDSN(dsn)
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".wifi_billing_*.sql.gz")
	if err != nil {
		return "", fmt.Errorf("membuat file backup sementara: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()

	// The URI in argv has no password; libpq reads the password from the
	// process environment instead.
	cmd := exec.CommandContext(ctx, "pg_dump", "--format=plain", "--no-owner", "--no-acl", "--dbname="+publicDSN)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+password)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("membuka output pg_dump: %w", err)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("menjalankan pg_dump: %w", err)
	}
	gzipWriter := gzip.NewWriter(tmp)
	written, copyErr := io.Copy(gzipWriter, stdout)
	zipErr := gzipWriter.Close()
	if copyErr != nil || zipErr != nil {
		_ = cmd.Process.Kill()
	}
	cmdErr := cmd.Wait()
	if copyErr != nil {
		return "", fmt.Errorf("menyalin dump SQL: %w", copyErr)
	}
	if zipErr != nil {
		return "", fmt.Errorf("mengompresi dump SQL: %w", zipErr)
	}
	if cmdErr != nil {
		return "", fmt.Errorf("pg_dump gagal: %w: %s", cmdErr, strings.TrimSpace(stderr.String()))
	}
	if written == 0 {
		return "", errors.New("pg_dump menghasilkan output kosong")
	}
	if err := tmp.Sync(); err != nil {
		return "", fmt.Errorf("menyimpan backup: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("menutup backup: %w", err)
	}
	info, err := os.Stat(tmpPath)
	if err != nil || info.Size() == 0 {
		return "", errors.New("hasil backup kosong atau tidak dapat dibaca")
	}
	finalPath := filepath.Join(dir, "wifi_billing_"+time.Now().UTC().Format("20060102T150405.000000000Z")+".sql.gz")
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", fmt.Errorf("menyimpan hasil backup: %w", err)
	}
	return finalPath, nil
}

func splitDSN(dsn string) (string, string, error) {
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return "", "", errors.New("POSTGRES_URL harus berupa URI postgres:// atau postgresql:// yang valid")
	}
	password := ""
	if u.User != nil {
		password, _ = u.User.Password()
		u.User = url.User(u.User.Username())
	}
	query := u.Query()
	if query.Has("password") {
		password = query.Get("password")
		query.Del("password")
		u.RawQuery = query.Encode()
	}
	return u.String(), password, nil
}

func sendDocument(ctx context.Context, client *http.Client, token, chatID, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("membuka backup: %w", err)
	}
	defer file.Close()
	reader, writer := io.Pipe()
	multipartWriter := multipart.NewWriter(writer)
	go func() {
		if err := multipartWriter.WriteField("chat_id", chatID); err != nil {
			_ = writer.CloseWithError(err)
			return
		}
		part, err := multipartWriter.CreateFormFile("document", filepath.Base(path))
		if err == nil {
			_, err = io.Copy(part, file)
		}
		if err == nil {
			err = multipartWriter.Close()
		}
		_ = writer.CloseWithError(err)
	}()
	requestCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, "https://api.telegram.org/bot"+token+"/sendDocument", reader)
	if err != nil {
		_ = reader.CloseWithError(err)
		return errors.New("membuat permintaan Telegram gagal")
	}
	req.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	resp, err := client.Do(req)
	if err != nil {
		_ = reader.CloseWithError(err)
		return errors.New("koneksi ke Telegram gagal atau waktu pengiriman habis")
	}
	defer resp.Body.Close()
	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&result); err != nil {
		return fmt.Errorf("respons Telegram tidak valid (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK || !result.OK {
		return fmt.Errorf("Telegram menolak dokumen (HTTP %d): %s", resp.StatusCode, result.Description)
	}
	return nil
}
