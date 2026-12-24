#!/bin/sh
set -eu

# Jalankan migrasi tabel sigap_* saja (aman, forward-only, tidak menyentuh tabel SIPESAT)
echo "[sigap-plus] Menjalankan migrasi database..."
attempt=1
until /app/sigap-plus migrate --force; do
    if [ "$attempt" -ge 15 ]; then
        echo "[sigap-plus] Gagal menjalankan migrasi setelah 15 percobaan."
        exit 1
    fi
    echo "[sigap-plus] Menunggu PostgreSQL siap ($attempt/15)..."
    attempt=$((attempt + 1))
    sleep 2
done

# Pastikan akun Super Admin awal tersedia secara idempoten
echo "[sigap-plus] Memastikan akun Super Admin awal (db:seed)..."
/app/sigap-plus db:seed --force

echo "[sigap-plus] Menjalankan server SIGAP+ pada ${SERVER_HOST:-0.0.0.0}:${SERVER_PORT:-8081}..."
exec /app/sigap-plus
