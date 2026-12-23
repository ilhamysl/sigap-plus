package parser

import (
	"regexp"
	"strings"
)

// DefaultSensitiveKeywords adalah daftar kata kunci sensitif bawaan.
var DefaultSensitiveKeywords = []string{"cuti", "rahasia", "pribadi", "mutasi", "teguran", "pensiun"}

// SensitivityResult menyimpan hasil penyaringan surat sensitif/rahasia.
type SensitivityResult struct {
	IsSensitive    bool   `json:"is_sensitive"`
	MatchedKeyword string `json:"matched_keyword,omitempty"`
	Route          string `json:"route"` // "personal" | "group"
}

// ParseResult menyimpan hasil ekstraksi informasi surat masuk.
type ParseResult struct {
	Route          string `json:"route"`
	IsSensitive    bool   `json:"is_sensitive"`
	MatchedKeyword string `json:"matched_keyword,omitempty"`
	IsFallback     bool   `json:"is_fallback"`
	NoSurat        string `json:"no_surat,omitempty"`
	Judul          string `json:"judul,omitempty"`
	Perihal        string `json:"perihal,omitempty"`
	NamaKegiatan   string `json:"nama_kegiatan,omitempty"`
	Tanggal        string `json:"tanggal,omitempty"`
	JamWaktu       string `json:"jam_waktu,omitempty"`
	Waktu          string `json:"waktu,omitempty"`
	Tempat         string `json:"tempat,omitempty"`
	Lokasi         string `json:"lokasi,omitempty"`
}

var (
	reMultiSpace      = regexp.MustCompile(`\s+`)
	reTemplateVar     = regexp.MustCompile(`\$\{[^}]+\}`)
	reLeadingColon    = regexp.MustCompile(`^\s*[:;]+\s*`)
	rePunctOnly       = regexp.MustCompile(`^[:\-–—.,;]+$`)
	reRightColNoise   = regexp.MustCompile(`\s{3,}(?:Yth\.?|Kepada|Di\s*[-–—]?|TEMPAT|Makassar\b).*$`)
	reHeaderLabel     = regexp.MustCompile(`(?i)^(nomor|no\.?|sifat|lamp(?:iran)?\.?|perihal|hal)\s*:?$`)
	reHeaderStop      = regexp.MustCompile(`(?i)^(?:yth\.?|kepada|di\s*[-–—]?$|tempat$|dalam rangka|sehubungan|berdasarkan|dengan hormat|nomor|sifat|lampiran|perihal|hal\b)`)
	reLineNomor       = regexp.MustCompile(`(?i)^\s*nomor(?:\s+nomor)?\s*(?::\s*|\s{2,}|\s+)(.+)$`)
	reLinePerihal     = regexp.MustCompile(`(?i)^\s*(?:perihal|hal)\s*(?::\s*|\s{2,})(.*)$`)
	reLineLampiran    = regexp.MustCompile(`(?i)^\s*lamp(?:iran)?\.?\s*(?::\s*|\s{2,})(.*)$`)
	reLampiranCount   = regexp.MustCompile(`(?i)^(?:-|nihil|\d+\s*(?:\([^)]+\)\s*)?(?:lembar|berkas|rangkap|eksemplar|lampiran|set|buah|hal)\.?|\.+\s*hal)$`)
	reOverlayNomor    = regexp.MustCompile(`\b(?:[A-Z]{1,4}\.?)?\d{1,4}(?:\.\d+)*/[^\s/]+/[^\s/]+(?:/[^\s/]+)*\b`)
	reURLNoise        = regexp.MustCompile(`(?i)(?:https?|www\.|\.go\.id|\.co\.id|\.us|\.com|\.org|\?)`)
	reDateSlash       = regexp.MustCompile(`^\d{1,2}/\d{1,2}/\d{2,4}$`)
	reSchedLabel      = regexp.MustCompile(`(?i)^(hari\s*(?:/|,|dan)?\s*(?:tanggal|tgl\.?)|tanggal|waktu|pukul|jam|tempat|lokasi|acara|agenda|kegiatan)\s*:?$`)
	reSchedStop       = regexp.MustCompile(`(?i)^(?:demikian|sehubungan|atas perhatian|berkenaan|keterangan|catatan|pakaian|dress\s*code|acara|agenda|kegiatan|tempat|lokasi|hari|waktu|pukul|jam)\b`)
	reInlineHari      = regexp.MustCompile(`(?im)^\s*(?:hari\s*(?:/|,|dan)?\s*(?:tanggal|tgl\.?)|tanggal)\s*:\s*([^\n]+)`)
	reInlineWaktu     = regexp.MustCompile(`(?im)^\s*(?:waktu|pukul|jam)\s*:\s*([^\n]+)`)
	reInlineTempat    = regexp.MustCompile(`(?i)^\s*(?:tempat|lokasi)\s*:\s*(.*)$`)
	reTempatStop      = regexp.MustCompile(`(?i)^(?:acara|agenda|kegiatan|demikian|sehubungan|atas perhatian|keterangan|catatan|pakaian|dress\s*code|berkenaan)\b`)
	reInlineAcara     = regexp.MustCompile(`(?i)^\s*(?:acara|agenda|kegiatan)\s*:\s*(.*)$`)
	reAcaraStop       = regexp.MustCompile(`(?i)^(?:hari\s*(?:/|,|dan)?\s*(?:tanggal|tgl\.?)|waktu|pukul|tempat|lokasi|demikian|sehubungan|atas perhatian|keterangan|catatan|pakaian|berkenaan)\b`)
	reRalat           = regexp.MustCompile(`(?i)(?:diralat|diubah)\s+menjadi\s*:\s*`)
	reZoomHint        = regexp.MustCompile(`(?i)(?:link\s*zoom|id\s*rapat|zoom\s*meeting|us\d+web\.zoom\.us)`)
	reZoomID          = regexp.MustCompile(`(?im)^\s*id\s*rapat\s*:\s*([^\n]+)`)
	reTentangLine     = regexp.MustCompile(`(?i)^\s*T\s*E\s*N\s*T\s*A\s*N\s*G\s*$`)
	reTentangStop     = regexp.MustCompile(`(?i)^(?:sehubungan|dalam rangka|berdasarkan|menindaklanjuti|bersama ini|demikian|menimbang|mengingat|kepala\s+)\b`)
	reDocTitle        = regexp.MustCompile(`(?im)^\s*((?:SURAT\s+(?:EDARAN|TUGAS|PERINTAH|REKOMENDASI|IZIN\s+CUTI[^\n]*|PERNYATAAN[^\n]*|PENGANTAR[^\n]*|KEPUTUSAN|KETERANGAN|PEMBERITAHUAN)|KEPUTUSAN\s+KEPALA[^\n]*|PENGUMUMAN|NOTA\s+DINAS))\s*$`)
	reDasarTentang    = regexp.MustCompile(`(?i)(?:tentang|perihal|untuk\s+mengikuti|untuk\s+menghadiri|dalam\s+rangka)\s+([^\n.]{8,160})`)
	reUntukLine       = regexp.MustCompile(`(?i)^\s*untuk\s*:\s*(.*)$`)
	reUntukStop       = regexp.MustCompile(`(?i)^(?:demikian|ditetapkan|dikeluarkan|makassar,|tembusan|catatan|hari|tanggal|waktu|tempat)\b`)
)

// ParseKeywordList memecah string CSV keyword menjadi slice yang bersih.
func ParseKeywordList(csv string) []string {
	var out []string
	for _, p := range strings.Split(csv, ",") {
		if s := strings.ToLower(strings.TrimSpace(p)); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return DefaultSensitiveKeywords
	}
	return out
}

// FilterSensitive memeriksa apakah perihal mengandung kata kunci sensitif
// atau sifat surat dari SRIKANDI bertanda rahasia/terbatas.
func FilterSensitive(perihal, sifat string, keywords []string) SensitivityResult {
	if len(keywords) == 0 {
		keywords = DefaultSensitiveKeywords
	}
	sifatLow := strings.ToLower(strings.TrimSpace(sifat))
	if strings.Contains(sifatLow, "rahasia") || strings.Contains(sifatLow, "terbatas") {
		return SensitivityResult{IsSensitive: true, MatchedKeyword: "sifat:" + sifatLow, Route: "personal"}
	}
	low := strings.ToLower(perihal)
	for _, kw := range keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" && strings.Contains(low, kw) {
			return SensitivityResult{IsSensitive: true, MatchedKeyword: kw, Route: "personal"}
		}
	}
	return SensitivityResult{IsSensitive: false, Route: "group"}
}

func cleanWhitespace(s string) string {
	return strings.TrimSpace(reMultiSpace.ReplaceAllString(s, " "))
}

func stripRightCol(s string) string {
	return strings.TrimSpace(reRightColNoise.ReplaceAllString(s, ""))
}

func cleanTemplateValue(s string) string {
	s = stripRightCol(s)
	stripped := reTemplateVar.ReplaceAllString(s, "")
	stripped = reLeadingColon.ReplaceAllString(stripped, "")
	cleaned := cleanWhitespace(stripped)
	if cleaned == "" || rePunctOnly.MatchString(cleaned) {
		return ""
	}
	return cleaned
}

func isValidNomor(s string) bool {
	if s == "" || strings.HasPrefix(s, "/") || len(s) < 5 {
		return false
	}
	return strings.Contains(s, "/") || strings.Contains(strings.ToUpper(s), "TAHUN")
}

func isPlaceholderPerihal(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || len(s) < 4 {
		return true
	}
	return reLampiranCount.MatchString(s)
}

func collectHeaderContinuation(rawLines []string, startIdx int) string {
	var parts []string
	for j := startIdx; j < len(rawLines) && j < startIdx+4; j++ {
		raw := stripRightCol(rawLines[j])
		t := strings.TrimSpace(raw)
		if t == "" {
			break
		}
		// Lewati baris placeholder seperti ": ${hal}"
		if cleanTemplateValue(t) == "" {
			continue
		}
		if reHeaderStop.MatchString(t) {
			break
		}
		if v := cleanTemplateValue(t); v != "" {
			parts = append(parts, v)
		}
	}
	return cleanWhitespace(strings.Join(parts, " "))
}

// ExtractHeaderFields mengekstrak nomor surat dan perihal/hal dari kop surat.
func ExtractHeaderFields(normalizedText string) (noSuratPDF, perihalPDF string) {
	rawLines := strings.Split(normalizedText, "\n")
	limit := len(rawLines)
	if limit > 50 {
		limit = 50
	}
	topRaw := rawLines[:limit]
	topLines := make([]string, limit)
	for i := 0; i < limit; i++ {
		topLines[i] = strings.TrimSpace(stripRightCol(topRaw[i]))
	}

	// 1) Tabel kop surat vertikal
	for i := 0; i < len(topLines); i++ {
		if reHeaderLabel.MatchString(topLines[i]) {
			var labels []string
			j := i
			for j < len(topLines) && reHeaderLabel.MatchString(topLines[j]) {
				m := reHeaderLabel.FindStringSubmatch(topLines[j])
				labels = append(labels, strings.ReplaceAll(strings.ToLower(m[1]), ".", ""))
				j++
			}
			if len(labels) >= 2 {
				for j < len(topLines) && (topLines[j] == "" || topLines[j] == ":") {
					j++
				}
				for k := 0; k < len(labels) && j < len(topLines); k++ {
					lbl := labels[k]
					if (lbl == "perihal" || lbl == "hal") && k == len(labels)-1 {
						var parts []string
						for j < len(topLines) && topLines[j] != "" && !reHeaderStop.MatchString(topLines[j]) {
							parts = append(parts, topLines[j])
							j++
						}
						if val := cleanTemplateValue(strings.Join(parts, " ")); !isPlaceholderPerihal(val) && perihalPDF == "" {
							perihalPDF = val
						}
					} else {
						val := cleanTemplateValue(topLines[j])
						if (lbl == "nomor" || lbl == "no") && isValidNomor(val) && noSuratPDF == "" {
							noSuratPDF = val
						} else if (lbl == "perihal" || lbl == "hal") && !isPlaceholderPerihal(val) && perihalPDF == "" {
							perihalPDF = val
						}
						j++
					}
				}
				break
			}
		}
	}

	// 2) Scan per baris untuk Nomor, Perihal/Hal (termasuk overlay 2 baris & tanpa titik dua) dan Lampiran
	var lampiranVal string
	for i := 0; i < len(topRaw); i++ {
		line := stripRightCol(topRaw[i])

		if noSuratPDF == "" {
			if m := reLineNomor.FindStringSubmatch(line); len(m) > 1 {
				cand := cleanTemplateValue(m[1])
				if isValidNomor(cand) {
					noSuratPDF = cand
				} else if i+1 < len(topRaw) {
					// Kasus overlay SRIKANDI: "Nomor : ${nomor_naskah}/2023" diikuti nilai asli di baris bawah
					if nextVal := cleanTemplateValue(topRaw[i+1]); isValidNomor(nextVal) {
						noSuratPDF = nextVal
					}
				}
			}
		}

		if perihalPDF == "" {
			if m := reLinePerihal.FindStringSubmatch(line); len(m) > 1 {
				first := cleanTemplateValue(m[1])
				cont := collectHeaderContinuation(topRaw, i+1)
				// Cek jika baris sebelumnya adalah potongan perihal yang tergeser (kasus kop 2 kolom)
				var prevPart string
				if i > 0 {
					prevTrim := strings.TrimSpace(stripRightCol(topRaw[i-1]))
					if strings.HasPrefix(strings.ToLower(prevTrim), "n ") && strings.Contains(prevTrim, ":") {
						if idx := strings.Index(prevTrim, ":"); idx >= 0 {
							prevPart = cleanTemplateValue(prevTrim[idx+1:])
						}
					}
				}
				combined := cleanWhitespace(strings.Join([]string{prevPart, first, cont}, " "))
				if !isPlaceholderPerihal(combined) {
					perihalPDF = combined
				}
			}
		}

		if lampiranVal == "" {
			if m := reLineLampiran.FindStringSubmatch(line); len(m) > 1 {
				first := cleanTemplateValue(m[1])
				cont := collectHeaderContinuation(topRaw, i+1)
				combined := cleanWhitespace(strings.Join([]string{first, cont}, " "))
				if !isPlaceholderPerihal(combined) && len(combined) >= 12 {
					lampiranVal = combined
				}
			}
		}
	}

	// Jika Perihal kosong / placeholder ("1 Lembar", ".... Hal"), pakai Lampiran bila isinya kalimat perihal panjang
	if perihalPDF == "" && lampiranVal != "" {
		perihalPDF = lampiranVal
	}

	// 3) Fallback pola nomor surat dinas pada seluruh teks (menangkap overlay layer SRIKANDI)
	if noSuratPDF == "" {
		for _, raw := range reOverlayNomor.FindAllString(normalizedText, -1) {
			if reURLNoise.MatchString(raw) || reDateSlash.MatchString(raw) {
				continue
			}
			cleaned := cleanTemplateValue(raw)
			if isValidNomor(cleaned) && len(strings.Split(cleaned, "/")) >= 3 {
				noSuratPDF = cleaned
				break
			}
		}
	}

	return noSuratPDF, perihalPDF
}

func extractMultilineInline(text string, startRe, stopRe *regexp.Regexp) string {
	lines := strings.Split(text, "\n")
	for i, ln := range lines {
		m := startRe.FindStringSubmatch(ln)
		if len(m) < 2 {
			continue
		}
		var parts []string
		if first := strings.TrimSpace(m[1]); first != "" {
			parts = append(parts, first)
		}
		for j := i + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" || stopRe.MatchString(t) {
				break
			}
			parts = append(parts, t)
		}
		if val := cleanTemplateValue(strings.Join(parts, " ")); val != "" {
			return val
		}
	}
	return ""
}

func parseScheduleBlock(text string) (tanggal, waktu, tempat, acara string) {
	lines := strings.Split(text, "\n")
	trimmed := make([]string, len(lines))
	for i, l := range lines {
		trimmed[i] = strings.TrimSpace(l)
	}

	// 1) Tabel jadwal vertikal
	for i := 0; i < len(trimmed); i++ {
		if reSchedLabel.MatchString(trimmed[i]) {
			var labels []string
			j := i
			for j < len(trimmed) && (reSchedLabel.MatchString(trimmed[j]) || trimmed[j] == "") {
				if trimmed[j] != "" {
					m := reSchedLabel.FindStringSubmatch(trimmed[j])
					rawLbl := strings.ToLower(m[1])
					switch {
					case strings.Contains(rawLbl, "hari") || strings.Contains(rawLbl, "tanggal") || strings.Contains(rawLbl, "tgl"):
						labels = append(labels, "tanggal")
					case strings.Contains(rawLbl, "waktu") || strings.Contains(rawLbl, "pukul") || strings.Contains(rawLbl, "jam"):
						labels = append(labels, "waktu")
					case strings.Contains(rawLbl, "tempat") || strings.Contains(rawLbl, "lokasi"):
						labels = append(labels, "tempat")
					default:
						labels = append(labels, "acara")
					}
				}
				j++
			}
			if len(labels) >= 2 {
				for j < len(trimmed) && (trimmed[j] == "" || trimmed[j] == ":") {
					j++
				}
				for k := 0; k < len(labels) && j < len(trimmed); k++ {
					key := labels[k]
					isLast := k == len(labels)-1
					var val string
					if isLast || key == "tempat" || key == "acara" {
						var parts []string
						for j < len(trimmed) && trimmed[j] != "" && !reSchedStop.MatchString(trimmed[j]) {
							parts = append(parts, trimmed[j])
							j++
							if key != "tempat" && key != "acara" && !isLast {
								break
							}
						}
						val = cleanTemplateValue(strings.Join(parts, " "))
					} else {
						val = cleanTemplateValue(trimmed[j])
						j++
					}
					switch key {
					case "tanggal":
						if val != "" && tanggal == "" {
							tanggal = val
						}
					case "waktu":
						if val != "" && waktu == "" {
							waktu = val
						}
					case "tempat":
						if val != "" && tempat == "" {
							tempat = val
						}
					case "acara":
						if val != "" && acara == "" {
							acara = val
						}
					}
				}
				break
			}
		}
	}

	// 2) Format inline
	if tanggal == "" {
		if m := reInlineHari.FindStringSubmatch(text); len(m) > 1 {
			tanggal = cleanTemplateValue(m[1])
		}
	}
	if waktu == "" {
		if m := reInlineWaktu.FindStringSubmatch(text); len(m) > 1 {
			waktu = cleanTemplateValue(m[1])
		}
	}
	if tempat == "" {
		tempat = extractMultilineInline(text, reInlineTempat, reTempatStop)
	}
	if acara == "" {
		acara = extractMultilineInline(text, reInlineAcara, reAcaraStop)
	}
	return tanggal, waktu, tempat, acara
}

// ExtractScheduleFields mengekstrak tanggal, waktu, tempat, dan acara dari teks PDF.
func ExtractScheduleFields(normalizedText string) (tanggal, waktu, tempat, acara string) {
	var rTgl, rWkt, rTmp, rAcr string
	if loc := reRalat.FindStringIndex(normalizedText); loc != nil {
		rTgl, rWkt, rTmp, rAcr = parseScheduleBlock(normalizedText[loc[1]:])
	}
	fTgl, fWkt, fTmp, fAcr := parseScheduleBlock(normalizedText)

	tanggal = firstNonEmpty(rTgl, fTgl)
	waktu = firstNonEmpty(rWkt, fWkt)
	tempat = firstNonEmpty(rTmp, fTmp)
	acara = firstNonEmpty(rAcr, fAcr)

	if tempat == "" && reZoomHint.MatchString(normalizedText) {
		if m := reZoomID.FindStringSubmatch(normalizedText); len(m) > 1 {
			if idVal := cleanTemplateValue(m[1]); idVal != "" {
				tempat = "Zoom Meeting (ID Rapat: " + idVal + ")"
			}
		}
		if tempat == "" {
			tempat = "Zoom Meeting (Online)"
		}
	}
	return tanggal, waktu, tempat, acara
}

func extractTentang(normalizedText string) string {
	lines := strings.Split(normalizedText, "\n")
	for i, ln := range lines {
		if !reTentangLine.MatchString(ln) {
			continue
		}
		j := i + 1
		for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
			j++
		}
		var parts []string
		for j < len(lines) {
			t := strings.TrimSpace(lines[j])
			if t == "" || reTentangStop.MatchString(t) {
				break
			}
			parts = append(parts, t)
			j++
		}
		if val := cleanTemplateValue(strings.Join(parts, " ")); val != "" {
			return val
		}
	}
	return ""
}

func extractSuratTugasSummary(normalizedText string) string {
	// Prioritaskan blok "Untuk :" jika ada
	if u := extractMultilineInline(normalizedText, reUntukLine, reUntukStop); u != "" {
		if r := []rune(u); len(r) > 140 {
			u = strings.TrimSpace(string(r[:140])) + "…"
		}
		return u
	}
	// Fallback: cari frasa setelah "tentang / dalam rangka / untuk mengikuti" pada 35 baris awal
	lines := strings.Split(normalizedText, "\n")
	if len(lines) > 35 {
		lines = lines[:35]
	}
	joined := cleanWhitespace(strings.Join(lines, " "))
	if m := reDasarTentang.FindStringSubmatch(joined); len(m) > 1 {
		val := strings.TrimRight(cleanTemplateValue(m[1]), ".,;:")
		if r := []rune(val); len(r) > 120 {
			val = strings.TrimSpace(string(r[:120])) + "…"
		}
		return val
	}
	return ""
}

// ParseSurat menjalankan filter sensitif dan ekstraksi detail kegiatan/waktu/lokasi.
func ParseSurat(perihal, sifat, text string, keywords []string) ParseResult {
	normalizedText := strings.ReplaceAll(text, "\r\n", "\n")
	noSuratPDF, headerPerihal := ExtractHeaderFields(normalizedText)

	var headerJudul string
	if m := reDocTitle.FindStringSubmatch(normalizedText); len(m) > 1 {
		headerJudul = cleanWhitespace(m[1])
	}

	tentang := extractTentang(normalizedText)
	perihalPDF := firstNonEmpty(headerPerihal, tentang)
	if perihalPDF == "" && headerJudul != "" {
		upper := strings.ToUpper(headerJudul)
		if strings.Contains(upper, "SURAT TUGAS") || strings.Contains(upper, "SURAT PERINTAH") || strings.Contains(upper, "SURAT REKOMENDASI") {
			if sum := extractSuratTugasSummary(normalizedText); sum != "" {
				perihalPDF = headerJudul + " - " + sum
			} else {
				perihalPDF = headerJudul
			}
		} else {
			perihalPDF = headerJudul
		}
	}

	perihalFinal := firstNonEmpty(perihalPDF, cleanTemplateValue(perihal))
	sens := FilterSensitive(perihalFinal, sifat, keywords)

	if sens.IsSensitive {
		return ParseResult{
			Route:          sens.Route,
			IsSensitive:    true,
			MatchedKeyword: sens.MatchedKeyword,
			IsFallback:     false,
			NoSurat:        noSuratPDF,
			Judul:          perihalFinal,
			Perihal:        perihalFinal,
			NamaKegiatan:   perihalFinal,
		}
	}

	tanggal, jamWaktu, tempat, acara := ExtractScheduleFields(normalizedText)
	var waktuParts []string
	if tanggal != "" {
		waktuParts = append(waktuParts, tanggal)
	}
	if jamWaktu != "" {
		waktuParts = append(waktuParts, jamWaktu)
	}
	waktu := strings.Join(waktuParts, ", ")

	judul := firstNonEmpty(acara, perihalFinal, headerJudul)
	isFallback := strings.TrimSpace(normalizedText) == "" || (waktu == "" && tempat == "")

	return ParseResult{
		Route:        sens.Route,
		IsSensitive:  false,
		IsFallback:   isFallback,
		NoSurat:      noSuratPDF,
		Judul:        judul,
		Perihal:      perihalFinal,
		NamaKegiatan: judul,
		Tanggal:      tanggal,
		JamWaktu:     jamWaktu,
		Waktu:        waktu,
		Tempat:       tempat,
		Lokasi:       tempat,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
