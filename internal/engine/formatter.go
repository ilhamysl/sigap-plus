package engine

import (
	"fmt"
	"regexp"
	"strings"

	"go-srikandi/internal/parser"
	"go-srikandi/internal/srikandi"
)

var reFileClean = regexp.MustCompile(`[^\p{L}\p{N} ._-]+`)

func safeFilename(s string) string {
	s = strings.TrimSpace(reFileClean.ReplaceAllString(s, " "))
	s = strings.Join(strings.Fields(s), "_")
	if r := []rune(s); len(r) > 75 {
		s = strings.Trim(string(r[:75]), "_-.")
	}
	if s == "" {
		s = "naskah_masuk"
	}
	return s + ".pdf"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "-"
}

// FormatGroupMessage menyusun caption WA untuk surat jalur umum (Grup Pegawai).
func FormatGroupMessage(kop string, n srikandi.Naskah, pr parser.ParseResult) string {
	nomor := firstNonEmpty(n.Nomor, pr.NoSurat)
	pengirim := firstNonEmpty(n.Instansi, n.Pengirim)
	perihal := firstNonEmpty(n.Hal, pr.Perihal)

	var b strings.Builder
	fmt.Fprintf(&b, "*%s*\n\n", firstNonEmpty(kop, "SURAT MASUK SRIKANDI"))
	fmt.Fprintf(&b, "📄 *Nomor:* %s\n", nomor)
	fmt.Fprintf(&b, "🏛️ *Pengirim:* %s\n", pengirim)
	fmt.Fprintf(&b, "📌 *Perihal:* %s", perihal)

	if !pr.IsFallback {
		fmt.Fprintf(&b, "\n\n*Detail Kegiatan:*")
		if pr.NamaKegiatan != "" {
			fmt.Fprintf(&b, "\n• *Kegiatan:* %s", pr.NamaKegiatan)
		}
		if pr.Tanggal != "" {
			fmt.Fprintf(&b, "\n• *Hari/Tanggal:* %s", pr.Tanggal)
		}
		if pr.JamWaktu != "" {
			fmt.Fprintf(&b, "\n• *Waktu:* %s", pr.JamWaktu)
		} else if pr.Tanggal == "" && pr.Waktu != "" {
			fmt.Fprintf(&b, "\n• *Waktu:* %s", pr.Waktu)
		}
		if pr.Tempat != "" {
			fmt.Fprintf(&b, "\n• *Tempat:* %s", pr.Tempat)
		}
	}

	return b.String()
}

// FormatSensitiveMessage menyusun notifikasi ringkas untuk surat privat/sensitif (WA Personal).
func FormatSensitiveMessage(kop string, n srikandi.Naskah, pr parser.ParseResult) string {
	nomor := firstNonEmpty(n.Nomor, pr.NoSurat)
	perihal := firstNonEmpty(n.Hal, pr.Perihal)

	var b strings.Builder
	fmt.Fprintf(&b, "🔒 *%s (RAHASIA)*\n\n", firstNonEmpty(kop, "SURAT MASUK SRIKANDI"))
	fmt.Fprintf(&b, "📄 *Nomor:* %s\n", nomor)
	fmt.Fprintf(&b, "📌 *Perihal:* %s", perihal)
	return b.String()
}

// FormatSessionExpiredAlert menyusun peringatan ke WA Admin saat sesi SRIKANDI habis.
func FormatSessionExpiredAlert(kop string) string {
	return fmt.Sprintf(
		"⚠️ *Peringatan %s*\n\nSesi login SRIKANDI telah habis dan gagal diperpanjang otomatis.\nSilakan login ulang ke srikandi.arsip.go.id, jalankan Bookmarklet, lalu tempel Kode Sambung baru di Web Admin SIPESAT.",
		firstNonEmpty(kop, "SIPESAT"),
	)
}
