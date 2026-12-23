package engine

import (
	"regexp"
	"strings"

	"go-srikandi/internal/storage"
)

// NormalizeWANumber menormalkan nomor WA ke format standar wa_gateway (hanya angka,
// kode negara 62 untuk nomor Indonesia: 08xxx -> 628xxx, +62 8xxx -> 628xxx, 8xxx -> 628xxx).
func NormalizeWANumber(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	switch {
	case strings.HasPrefix(d, "00"):
		d = d[2:]
	case strings.HasPrefix(d, "0"):
		d = "62" + d[1:]
	case strings.HasPrefix(d, "8"):
		d = "62" + d
	}
	if len(d) < 10 || len(d) > 15 || d[0] == '0' {
		return "", false
	}
	return d, true
}

var reSpaceCollapse = regexp.MustCompile(`\s+`)

func normalizeMatchText(s string) string {
	return strings.ToLower(strings.TrimSpace(reSpaceCollapse.ReplaceAllString(s, " ")))
}

// containsWordBoundary memeriksa apakah needle muncul di haystack dengan batas kata
// (bukan bagian tengah kata lain) secara case-insensitive.
func containsWordBoundary(haystackNorm, needle string) bool {
	n := normalizeMatchText(needle)
	if len([]rune(n)) < 2 {
		return false
	}
	// Escape karakter regex dan izinkan spasi fleksibel antar kata.
	parts := strings.Fields(n)
	escaped := make([]string, len(parts))
	for i, p := range parts {
		escaped[i] = regexp.QuoteMeta(p)
	}
	pattern := `(?:^|[^\p{L}\p{N}])` + strings.Join(escaped, `\s+`) + `(?:$|[^\p{L}\p{N}])`
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(haystackNorm)
}

// MatchEmployees mencari semua karyawan aktif yang nama atau alias-nya cocok dengan teks
// (case-insensitive, word-boundary).
func MatchEmployees(text string, employees []storage.Employee) []storage.Employee {
	haystack := normalizeMatchText(text)
	if haystack == "" || len(employees) == 0 {
		return nil
	}
	var matched []storage.Employee
	for _, emp := range employees {
		if !emp.IsActive {
			continue
		}
		candidates := []string{emp.Name}
		if strings.TrimSpace(emp.Aliases) != "" {
			for _, a := range strings.Split(emp.Aliases, ",") {
				if t := strings.TrimSpace(a); t != "" {
					candidates = append(candidates, t)
				}
			}
		}
		for _, c := range candidates {
			if containsWordBoundary(haystack, c) {
				matched = append(matched, emp)
				break
			}
		}
	}
	return matched
}

// PrivateTargetResult menyimpan hasil resolusi tujuan pesan privat beserta keterangannya.
type PrivateTargetResult struct {
	Targets          []string
	MatchedEmployees []storage.Employee
	MatchedIn        string // "perihal" | "pdf" | ""
	SkipReason       string
}

// ResolvePrivateTargets menyusun daftar nomor WA tujuan surat privat berdasarkan dua toggle
// independen (personal & employee) dengan deduplikasi nomor.
func ResolvePrivateTargets(
	cfg *storage.AppSetting,
	perihal string,
	pdfText string,
	employees []storage.Employee,
) PrivateTargetResult {
	var res PrivateTargetResult
	seen := map[string]bool{}

	addTarget := func(raw string) {
		norm, ok := NormalizeWANumber(raw)
		if !ok {
			return
		}
		if !seen[norm] {
			seen[norm] = true
			res.Targets = append(res.Targets, norm)
		}
	}

	if cfg.PrivateSendToPersonalEnabled && strings.TrimSpace(cfg.PersonalPhone) != "" {
		addTarget(cfg.PersonalPhone)
	}

	if cfg.PrivateSendToEmployeeEnabled {
		matched := MatchEmployees(perihal, employees)
		if len(matched) > 0 {
			res.MatchedIn = "perihal"
		} else if strings.TrimSpace(pdfText) != "" {
			matched = MatchEmployees(pdfText, employees)
			if len(matched) > 0 {
				res.MatchedIn = "pdf"
			}
		}
		res.MatchedEmployees = matched
		for _, emp := range matched {
			addTarget(emp.WANumber)
		}
	}

	if len(res.Targets) == 0 {
		switch {
		case !cfg.PrivateSendToPersonalEnabled && !cfg.PrivateSendToEmployeeEnabled:
			res.SkipReason = "kedua opsi pengiriman surat privat (personal & karyawan) nonaktif"
		case cfg.PrivateSendToPersonalEnabled && !cfg.PrivateSendToEmployeeEnabled:
			res.SkipReason = "nomor WA personal kosong atau tidak valid"
		case !cfg.PrivateSendToPersonalEnabled && cfg.PrivateSendToEmployeeEnabled:
			res.SkipReason = "tidak ada karyawan aktif yang cocok pada perihal maupun isi PDF"
		default:
			res.SkipReason = "nomor WA personal kosong/tidak valid dan tidak ada karyawan yang cocok"
		}
	}
	return res
}
