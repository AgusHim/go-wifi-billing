# Menjalankan aplikasi dengan PostgreSQL container yang sudah ada

Compose menghubungkan aplikasi dan backup ke container `nexabill-db-1` melalui jaringan Docker yang sama. Port PostgreSQL tidak perlu dipublikasikan ke host. Container `postgres_db` lama milik proyek ini tidak dipakai.

1. Temukan nama jaringan milik `nexabill-db-1` di server:

   ```sh
   docker inspect nexabill-db-1 --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
   ```

2. Di `.env`, set `POSTGRES_DOCKER_NETWORK` ke nama jaringan hasil perintah tersebut. Isi `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, dan `POSTGRES_PORT=5432` sesuai database di container itu. Kosongkan `POSTGRES_URL`; jika diisi, nilainya akan diprioritaskan. Set `INITIAL_OWNER_EMAIL` ke email tepat satu pengguna aktif yang memang akan menjadi owner. Set `APP_PORT=8081` bila port host 8080 sudah dipakai.
3. Pastikan user `radius_user` dan database `cantika` benar-benar ada di `nexabill-db-1` sebelum menjalankan migrasi aplikasi.
4. Jalankan `docker compose up -d --build --force-recreate app`, lalu periksa `docker compose logs --tail=50 app` dan `curl -i http://127.0.0.1:8081/`. Respons HTTP 404 pada `/` tetap membuktikan aplikasi dapat diakses.

Nama `nexabill-db-1` dan port 5432 adalah alamat di dalam jaringan Docker; port host 5433 yang hanya terikat ke `127.0.0.1` tidak digunakan oleh aplikasi. Jika data lama perlu dipindah, restore ke database tujuan sebelum aplikasi mulai melayani trafik.
