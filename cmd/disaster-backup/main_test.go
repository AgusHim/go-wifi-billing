package main

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDumpSQLCreatesCompressedFile(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	if err := os.Mkdir(binDir, 0700); err != nil {
		t.Fatal(err)
	}
	stub := "#!/bin/sh\n[ \"$PGPASSWORD\" = \"secret\" ] || exit 5\n[ \"$4\" = \"--dbname=postgres://example@example/db\" ] || exit 6\nprintf '%s\\n' 'CREATE TABLE backup_test (id integer);'\n"
	if err := os.WriteFile(filepath.Join(binDir, "pg_dump"), []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	path, err := dumpSQL(context.Background(), "postgres://example:secret@example/db", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, ".sql.gz") {
		t.Fatalf("unexpected backup path: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "CREATE TABLE backup_test (id integer);\n" {
		t.Fatalf("unexpected SQL: %q", data)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("backup permissions: %o", info.Mode().Perm())
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestSendDocumentUploadsBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "backup.sql.gz")
	if err := os.WriteFile(path, []byte("compressed backup"), 0600); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || !strings.HasSuffix(req.URL.Path, "/sendDocument") {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		if err := req.ParseMultipartForm(1024); err != nil {
			t.Fatal(err)
		}
		if req.FormValue("chat_id") != "-123" {
			t.Errorf("unexpected chat id: %q", req.FormValue("chat_id"))
		}
		file, header, err := req.FormFile("document")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		if header.Filename != "backup.sql.gz" || string(data) != "compressed backup" {
			t.Errorf("unexpected document: %s %q", header.Filename, data)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Header: make(http.Header)}, nil
	})}
	if err := sendDocument(context.Background(), client, "token", "-123", path); err != nil {
		t.Fatal(err)
	}
}
