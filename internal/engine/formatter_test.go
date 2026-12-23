package engine

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"go-srikandi/internal/parser"
	"go-srikandi/internal/srikandi"
)

func TestAuditAllOfficialSamples(t *testing.T) {
	if os.Getenv("AUDIT_ALL_PDF") != "1" {
		t.Skip("set AUDIT_ALL_PDF=1 untuk menjalankan audit 85 sampel PDF")
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext tidak ditemukan di PATH")
	}
	dir := filepath.Join("..", "..", "..", "n8n-srikandi", "tests", "samples", "official")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("folder sampel tidak ditemukan: %v", err)
	}
	total, emptyText, badPerihal, badNomor, hasSched := 0, 0, 0, 0, 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".pdf") {
			continue
		}
		total++
		fname := e.Name()
		b, _ := os.ReadFile(filepath.Join(dir, fname))
		txt, err := parser.ExtractTextFromPDF(context.Background(), b)
		if err != nil || strings.TrimSpace(txt) == "" {
			emptyText++
			fmt.Printf("[SCAN/EMPTY] %s\n", fname)
			continue
		}
		pr := parser.ParseSurat("", "Biasa", txt, nil)
		pBad := pr.Perihal == "" || len(pr.Perihal) < 6 || strings.Contains(strings.ToLower(pr.Perihal), "lembar") || strings.Contains(pr.Perihal, "....")
		nBad := pr.NoSurat == "" || strings.HasPrefix(pr.NoSurat, "/")
		if pBad {
			badPerihal++
		}
		if nBad {
			badNomor++
		}
		if !pr.IsFallback {
			hasSched++
		}
		if pBad || nBad {
			fmt.Printf("[ISSUE] %s\n   NoSurat=%q | Perihal=%q | Judul=%q\n", fname, pr.NoSurat, pr.Perihal, pr.Judul)
		}
	}
	fmt.Printf("\n=== SUMMARY: total=%d | scan/empty=%d | badPerihal=%d | badNomor=%d | hasSchedule=%d ===\n",
		total, emptyText, badPerihal, badNomor, hasSched)
}

func TestOfficialSampleCategories(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext tidak ditemukan di PATH")
	}
	dir := filepath.Join("..", "..", "..", "n8n-srikandi", "tests", "samples", "official")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("folder sampel tidak ditemukan: %v", err)
	}

	// Kelompokkan semua file per sub-kategori lalu pilih 1 secara acak per sub-kategori
	byCat := map[string][]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".pdf") {
			continue
		}
		name := e.Name()
		parts := strings.Split(name, "_")
		if len(parts) < 3 {
			continue
		}
		catParts := []string{}
		for _, p := range parts {
			if len(p) == 2 && p[0] >= '0' && p[0] <= '9' && p[1] >= '0' && p[1] <= '9' {
				break
			}
			catParts = append(catParts, p)
		}
		cat := strings.Join(catParts, "_")
		byCat[cat] = append(byCat[cat], name)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	picked := map[string]string{}
	for cat, list := range byCat {
		picked[cat] = list[rng.Intn(len(list))]
	}

	cats := make([]string, 0, len(picked))
	for c := range picked {
		cats = append(cats, c)
	}
	sort.Strings(cats)

	for _, cat := range cats {
		fname := picked[cat]
		b, err := os.ReadFile(filepath.Join(dir, fname))
		if err != nil {
			t.Errorf("gagal baca %s: %v", fname, err)
			continue
		}
		txt, err := parser.ExtractTextFromPDF(context.Background(), b)
		if err != nil {
			t.Errorf("pdftotext gagal untuk %s: %v", fname, err)
			continue
		}
		sifat := "Biasa"
		if strings.HasPrefix(cat, "RAHASIA_") {
			sifat = "Rahasia"
		}
		pr := parser.ParseSurat("", sifat, txt, nil)
		finalPerihal := firstNonEmpty(pr.Perihal, strings.TrimSuffix(fname, ".pdf"))
		n := srikandi.Naskah{
			Nomor:    pr.NoSurat,
			Hal:      finalPerihal,
			Instansi: "Uji Lokal",
			Sifat:    sifat,
		}
		var caption string
		if pr.IsSensitive {
			caption = FormatSensitiveMessage("SURAT MASUK SRIKANDI", n, pr)
		} else {
			caption = FormatGroupMessage("SURAT MASUK SRIKANDI", n, pr)
		}
		fmt.Printf("\n================ [%s] ================\nFile Asli : %s\nFile WA   : %s\nRoute     : %s (Fallback=%v)\n--- CAPTION ---\n%s\n",
			cat, fname, safeFilename(firstNonEmpty(finalPerihal, pr.Judul)), pr.Route, pr.IsFallback, caption)
	}
}
