#!/usr/bin/env bash
# Cek kesiapan VPS untuk go-srikandi (HANYA MEMBACA).
# Jalankan dari root repo: bash infra/cek-vps.sh
set +e
cd "$(dirname "$0")/.." || exit 1

ok()   { printf '  \033[32m✓\033[0m %s\n' "$*"; }
warn() { printf '  \033[33m!\033[0m %s\n' "$*"; }
bad()  { printf '  \033[31m✗\033[0m %s\n' "$*"; }
hdr()  { printf '\n== %s ==\n' "$*"; }

hdr "Sistem"
echo "  $(uname -srm) · $(date '+%F %T %Z')"
free -m | awk '/Mem:/{printf "  RAM: %s MB total, %s MB tersedia\n",$2,$7}'
df -h / | awk 'NR==2{printf "  Disk /: %s terpakai dari %s (sisa %s)\n",$5,$2,$4}'

hdr "Docker"
docker --version >/dev/null 2>&1 && ok "$(docker --version)" || bad "docker belum terpasang"
docker compose version >/dev/null 2>&1 && ok "$(docker compose version)" || bad "docker compose v2 belum terpasang"

hdr "infra/.env"
if [ -f infra/.env ]; then
  for k in ADMIN_PASSWORD DB_PASSWORD ENCRYPTION_KEY WA_SECRET; do
    v=$(grep -E "^$k=" infra/.env | tail -1 | cut -d= -f2-)
    if [ -n "$v" ]; then ok "$k terisi (${#v} karakter)"; else bad "$k kosong"; fi
  done
else
  bad "infra/.env belum dibuat (salin dari infra/.env.example)"
fi

hdr "Akses keluar VPS (SRIKANDI & WhatsApp)"
chk() {
  code=$(curl -s -o /tmp/cek.$$ -m 15 -A 'Mozilla/5.0 go-srikandi-cek' -w '%{http_code}' "$2")
  body=$(head -c 400 /tmp/cek.$$ 2>/dev/null); rm -f /tmp/cek.$$
  if echo "$body" | grep -qi 'just a moment\|cf-chl\|challenge-platform'; then
    bad "$1: DIBLOKIR Cloudflare (HTTP $code)"
    return
  fi
  case " $3 " in *" $code "*) ok "$1: HTTP $code";; *) warn "$1: HTTP $code (diharapkan $3)";; esac
}
chk "API SRIKANDI" "https://api.arsip.go.id/user/api/dashboard/announcement" "401 200"
chk "WhatsApp Web" "https://web.whatsapp.com/" "200 301 302"

hdr "Kontainer go-srikandi"
docker ps -a --format '  {{.Names}}\t{{.Status}}' 2>/dev/null | grep -E 'gosrikandi_' || warn "belum ada kontainer gosrikandi_*"
echo ""
