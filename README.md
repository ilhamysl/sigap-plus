# go-srikandi

Sistem otomatisasi notifikasi surat masuk **SRIKANDI → WhatsApp** berbasis **Go + PostgreSQL + Gateway WhatsApp (`whatsmeow`)**.

## Fitur Utama
- **Koneksi SRIKANDI Nyata:** Menggunakan Bookmarklet (setelah admin login normal melewati Captcha + MFA), polling API internal `api.arsip.go.id`, dan auto-refresh token otomatis.
- **Filter Surat Sensitif/Rahasia:** Surat yang perihalnya mengandung kata kunci sensitif (`cuti`, `rahasia`, `pribadi`, `mutasi`, `teguran`) atau bertanda sifat `Rahasia`/`Terbatas` otomatis dialihkan ke WA personal tanpa mengunduh/membaca PDF.
- **Ekstraksi Detail Acara Lokal:** Menggunakan `pdftotext` (`poppler-utils`) + parser Go untuk mengekstrak **Nama Kegiatan, Waktu, dan Lokasi/Zoom** dari PDF tanpa AI eksternal.
- **Baseline Anti-Banjir & Jam Tenang:** Polling pertama hanya mencatat garis awal surat lama; mendukung jam tenang (`21:00–06:00`).
- **Gateway WhatsApp Ringan (`wa/`):** Berbasis `whatsmeow` (image `scratch` ±18 MB, RAM ±20–60 MB), antrean persisten, jeda acak 3.5–8 detik, rate limit per jam & per target, tanpa port publik.

## Cara Menjalankan (Lokal / VPS dengan Docker Compose)

1. Salin konfigurasi lingkungan dan isi secret:
   ```bash
   cp infra/.env.example infra/.env
   ```
2. (Opsional di VPS) Cek kesiapan VPS dan akses ke `api.arsip.go.id`:
   ```bash
   bash infra/cek-vps.sh
   ```
3. Build dan jalankan seluruh stack (`postgres`, `wa_gateway`, `go_srikandi`):
   ```bash
   docker compose -f infra/docker-compose.yml --env-file infra/.env up -d --build
   ```
4. Buka Web Admin UI di `http://localhost:8080` (login sesuai `ADMIN_USERNAME` & `ADMIN_PASSWORD` di `infra/.env`):
   - Tautkan WhatsApp (scan QR atau kode pairing) → muat daftar grup.
   - Login `srikandi.arsip.go.id` → klik Bookmarklet → tempel Kode Sambung (`SLTSK1...`).
   - Klik **Cek Sekarang** untuk mencatat *baseline*, lalu aktifkan **Polling Otomatis**.

> **PENTING:** Jangan pernah menjalankan `docker compose down -v` di produksi agar sesi WhatsApp (`wa_data`) dan database (`pg_data`) tidak terhapus.
