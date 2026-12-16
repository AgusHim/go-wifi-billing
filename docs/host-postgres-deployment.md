# Menjalankan aplikasi dengan PostgreSQL di host

Compose sekarang menjalankan aplikasi tanpa membuat container PostgreSQL dan tanpa mempublikasikan port 5432. Container aplikasi dan backup mengakses PostgreSQL host lewat `host.docker.internal:5432`.

1. Di `.env` server baru, isi `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT`, dan `APP_PORT`. Kosongkan `POSTGRES_URL` bila memakai nilai tersebut. Bila `POSTGRES_URL` diisi, nilainya selalu diprioritaskan dan harus menunjuk ke PostgreSQL server baru.
2. Pastikan database dan user sudah ada di PostgreSQL host. PostgreSQL harus mendengarkan koneksi dari jaringan Docker, dan `pg_hba.conf` harus mengizinkan user/database tersebut dari subnet Docker yang digunakan. Batasi izin ke subnet yang diperlukan.
3. Jalankan `docker compose up -d --build`.
4. Periksa `docker compose logs app` untuk memastikan aplikasi terhubung ke PostgreSQL. Jika data dari server lama perlu dipindah, restore dump ke database host sebelum menjalankan aplikasi yang melayani trafik.

Port host 5432 tetap dimiliki PostgreSQL yang sudah terpasang. Service Compose hanya mempublikasikan port aplikasi (`APP_PORT`).
