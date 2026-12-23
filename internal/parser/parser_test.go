package parser

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilterSensitive(t *testing.T) {
	r1 := FilterSensitive("Permohonan Izin Cuti Tahunan", "Biasa", nil)
	if !r1.IsSensitive || r1.Route != "personal" || r1.MatchedKeyword != "cuti" {
		t.Fatalf("expected sensitive cuti, got %+v", r1)
	}

	r2 := FilterSensitive("Undangan Rapat Evaluasi", "Rahasia", nil)
	if !r2.IsSensitive || r2.Route != "personal" {
		t.Fatalf("expected sensitive by sifat Rahasia, got %+v", r2)
	}

	r3 := FilterSensitive("Undangan Rapat Koordinasi SPBE", "Biasa", nil)
	if r3.IsSensitive || r3.Route != "group" {
		t.Fatalf("expected group route, got %+v", r3)
	}
}

func TestParseSuratInlineAndRalat(t *testing.T) {
	sample := `
Nomor : 005/412/DISKOMINFO/2026
Sifat : Biasa
Perihal : Ralat Undangan Rapat Koordinasi

Semula:
Hari/Tanggal : Senin, 10 November 2026
Waktu : 09.00 WITA
Tempat : Ruang Rapat Lt. 2

Diralat Menjadi :
Hari/Tanggal : Selasa, 11 November 2026
Waktu : 13.30 WITA - selesai
Tempat : Aula Balaikota Makassar
Jl. Ahmad Yani No. 2
Acara : Rapat Koordinasi Integrasi SRIKANDI

Demikian kami sampaikan.
`
	res := ParseSurat("Ralat Undangan Rapat Koordinasi", "Biasa", sample, nil)
	if res.IsFallback {
		t.Fatalf("expected non-fallback, got %+v", res)
	}
	if res.NoSurat != "005/412/DISKOMINFO/2026" {
		t.Fatalf("unexpected NoSurat: %q", res.NoSurat)
	}
	if !strings.Contains(res.Waktu, "Selasa, 11 November 2026") || !strings.Contains(res.Waktu, "13.30 WITA") {
		t.Fatalf("expected ralat waktu, got %q", res.Waktu)
	}
	if !strings.Contains(res.Lokasi, "Aula Balaikota Makassar") {
		t.Fatalf("expected ralat lokasi, got %q", res.Lokasi)
	}
	if !strings.Contains(res.NamaKegiatan, "Rapat Koordinasi Integrasi SRIKANDI") {
		t.Fatalf("expected acara, got %q", res.NamaKegiatan)
	}
}

func TestParseSuratZoomFallback(t *testing.T) {
	sample := `
Nomor : 005/99/BKPSDMD/2026
Perihal : Undangan Sosialisasi Zoom

Hari/Tanggal : Rabu, 12 November 2026
Waktu : 10.00 WITA
Link Zoom : https://us06web.zoom.us/j/81234567890
ID Rapat : 812 3456 7890
`
	res := ParseSurat("Undangan Sosialisasi Zoom", "Biasa", sample, nil)
	if !strings.Contains(res.Lokasi, "Zoom Meeting") || !strings.Contains(res.Lokasi, "812 3456 7890") {
		t.Fatalf("expected Zoom fallback with ID, got %q", res.Lokasi)
	}
}

func TestExtractTextFromOfficialSamplePDF(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext tidak ditemukan di PATH; dilewati pada test lokal (tersedia di Docker)")
	}
	samplePath := filepath.Join("..", "..", "..", "n8n-srikandi", "tests", "samples", "03_undangan_1.pdf")
	b, err := os.ReadFile(samplePath)
	if err != nil {
		t.Skipf("sampel PDF tidak ditemukan di %s: %v", samplePath, err)
	}
	txt, err := ExtractTextFromPDF(context.Background(), b)
	if err != nil {
		t.Fatalf("ExtractTextFromPDF error: %v", err)
	}
	if strings.TrimSpace(txt) == "" {
		t.Fatalf("expected non-empty extracted PDF text")
	}
	res := ParseSurat("Undangan", "Biasa", txt, nil)
	if res.Route != "group" {
		t.Fatalf("expected group route, got %+v", res)
	}
}
