# Disaster backup PostgreSQL ke Telegram

Perintah `disaster-backup` membuat dump SQL lengkap dengan `pg_dump`, mengompresnya ke `.sql.gz`, menyimpan salinan lokal, lalu mengirim file itu lewat Telegram `sendDocument`. Perintah keluar dengan status gagal jika dump atau pengiriman gagal. Salinan lokal tetap tersedia jika Telegram gagal.

## Konfigurasi

Isi koneksi PostgreSQL lewat `POSTGRES_URL`, atau lewat `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, dan `POSTGRES_PORT` saat memakai Docker Compose. Isi juga `TELEGRAM_BOT_TOKEN` dan `TELEGRAM_CHAT_ID`. `BACKUP_DIR` opsional (default `backups`). Bot harus sudah ditambahkan ke chat tujuan dan dapat mengirim dokumen. Simpan token dan file backup di lokasi dengan akses terbatas; dump berisi data pelanggan dan kredensial yang tersimpan dalam database.

Di host, pasang `pg_dump` yang versinya sama atau lebih baru dari server PostgreSQL, lalu jalankan dari direktori proyek:

```sh
go run ./cmd/disaster-backup
```

Dengan Docker Compose, backup memakai container `nexabill-db-1` melalui jaringan `POSTGRES_DOCKER_NETWORK`. Jika `POSTGRES_URL` diisi, nilainya harus menunjuk ke database tujuan yang sama. Jalankan satu backup:

```sh
docker compose --profile backup run --rm backup
```

Untuk backup harian, jadwalkan perintah tersebut dengan cron pada host, misalnya pukul 02.00 waktu server:

```cron
0 2 * * * cd /path/to/go_wifi_billing && /usr/local/bin/docker compose --profile backup run --rm backup >> /var/log/wifi-billing-backup.log 2>&1
```

Ganti path sesuai instalasi. Pantau exit code/log. Telegram memiliki batas ukuran dokumen; bila dump terlalu besar, pengiriman gagal dan file lokal tetap ada. Simpan backup tambahan di storage terpisah dan terapkan retensi sesuai kebutuhan. Folder `backups/` tidak masuk Git atau image Docker.

## Pemulihan

Uji restore secara berkala ke database kosong. Contoh:

```sh
gzip -dc backups/wifi_billing_YYYYMMDDTHHMMSS.nnnnnnnnnZ.sql.gz | psql -v ON_ERROR_STOP=1 "$RESTORE_POSTGRES_URL"
```

Gunakan nama file yang benar dan set `RESTORE_POSTGRES_URL` ke database tujuan. Dump memakai `--no-owner --no-acl`, sehingga role tujuan perlu hak membuat schema dan objek. Backup ini mencakup isi satu database; file `.env`, role global PostgreSQL, dan storage file eksternal perlu dicadangkan terpisah.
