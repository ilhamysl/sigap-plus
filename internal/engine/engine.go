package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"go-srikandi/internal/crypto"
	"go-srikandi/internal/parser"
	"go-srikandi/internal/srikandi"
	"go-srikandi/internal/storage"
	"go-srikandi/internal/wa"
)

const alertCooldown = 12 * time.Hour

// Engine mengelola penjadwalan polling SRIKANDI, baseline, parsing PDF, dan pengiriman WA.
type Engine struct {
	Store *storage.Store
	Box   *crypto.Box
	WA    *wa.Client

	mu          sync.Mutex
	lastAlertAt time.Time
}

func New(store *storage.Store, box *crypto.Box, waClient *wa.Client) *Engine {
	return &Engine{Store: store, Box: box, WA: waClient}
}

// Start menjalankan loop scheduler tiap 1 menit di latar belakang sampai ctx dibatalkan.
func (e *Engine) Start(ctx context.Context) {
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			e.tick(ctx)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

func (e *Engine) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[engine] panic dipulihkan: %v", r)
		}
	}()
	cfg, err := e.Store.GetSetting()
	if err != nil || !cfg.Enabled || cfg.SrikandiStatus != storage.StatusAktif {
		return
	}
	now := time.Now()
	if cfg.QuietHoursEnabled && inQuietHours(now, cfg.QuietStart, cfg.QuietEnd) {
		return
	}
	interval := time.Duration(cfg.PollIntervalMin) * time.Minute
	if interval < time.Minute {
		interval = time.Minute
	}
	if cfg.SrikandiLastCheckAt != nil && now.Sub(*cfg.SrikandiLastCheckAt) < interval-10*time.Second {
		return
	}
	_, _ = e.CheckNow(ctx)
}

// ConnectSrikandi memvalidasi Kode Sambung, menguji koneksi, lalu menyimpannya terenkripsi.
func (e *Engine) ConnectSrikandi(ctx context.Context, kode string) (int, error) {
	ks, err := srikandi.ParseKodeSambung(kode)
	if err != nil {
		return 0, err
	}
	cli := srikandi.NewClient(ks.Token, ks.Param, nil)
	list, err := cli.NaskahMasuk(ctx, 20)
	if err != nil {
		return 0, fmt.Errorf("uji koneksi SRIKANDI gagal: %w", err)
	}
	sealed, err := e.Box.Seal(cli.Token)
	if err != nil {
		return 0, err
	}
	paramBytes, _ := json.Marshal(ks.Param)
	now := time.Now()
	if err := e.Store.UpdateSetting(map[string]any{
		"srikandi_token_enc":     sealed,
		"srikandi_param_json":    string(paramBytes),
		"srikandi_status":        storage.StatusAktif,
		"srikandi_last_err":      "",
		"srikandi_last_check_at": now,
	}); err != nil {
		return 0, err
	}
	e.Store.AddLog("srikandi", "info", fmt.Sprintf("SRIKANDI tersambung (%d naskah terbaca pada uji awal)", len(list)))
	return len(list), nil
}

// DisconnectSrikandi memutus sesi SRIKANDI dengan menghapus token & parameter akun
// (riwayat surat lama tetap dipertahankan agar tidak terjadi spam saat sambung ulang).
func (e *Engine) DisconnectSrikandi() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.Store.UpdateSetting(map[string]any{
		"srikandi_token_enc":  "",
		"srikandi_param_json": "",
		"srikandi_status":     storage.StatusMati,
		"srikandi_last_err":   "",
		"enabled":             false,
	}); err != nil {
		return err
	}
	e.Store.AddLog("srikandi", "info", "Koneksi SRIKANDI diputuskan dari Web Admin")
	return nil
}

// CheckNow menjalankan satu putaran pemeriksaan SRIKANDI secara langsung (dapat dipanggil dari UI).
func (e *Engine) CheckNow(ctx context.Context) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	cfg, err := e.Store.GetSetting()
	if err != nil {
		return "", err
	}
	if cfg.SrikandiTokenEnc == "" || cfg.SrikandiParamJSON == "" {
		return "", errors.New("SRIKANDI belum disambungkan")
	}

	token, err := e.Box.Open(cfg.SrikandiTokenEnc)
	if err != nil {
		return "", err
	}
	var param srikandi.Param
	if err := json.Unmarshal([]byte(cfg.SrikandiParamJSON), &param); err != nil {
		return "", errors.New("parameter akun SRIKANDI rusak")
	}

	cli := srikandi.NewClient(token, param, func(newTok string) {
		if sealed, sErr := e.Box.Seal(newTok); sErr == nil {
			_ = e.Store.UpdateSetting(map[string]any{"srikandi_token_enc": sealed})
			e.Store.AddLog("srikandi", "info", "Token SRIKANDI diperpanjang otomatis")
		}
	})

	now := time.Now()
	list, err := cli.NaskahMasuk(ctx, 20)
	if err != nil {
		if errors.Is(err, srikandi.ErrSesiHabis) {
			_ = e.Store.UpdateSetting(map[string]any{
				"srikandi_status":        storage.StatusPerluSambung,
				"srikandi_last_err":      err.Error(),
				"srikandi_last_check_at": now,
			})
			e.Store.AddLog("srikandi", "error", err.Error())
			e.notifySessionExpired(ctx, cfg)
			return "", err
		}
		_ = e.Store.UpdateSetting(map[string]any{
			"srikandi_last_err":      err.Error(),
			"srikandi_last_check_at": now,
		})
		e.Store.AddLog("srikandi", "warn", "Gagal polling SRIKANDI: "+err.Error())
		return "", err
	}

	_ = e.Store.UpdateSetting(map[string]any{
		"srikandi_status":        storage.StatusAktif,
		"srikandi_last_err":      "",
		"srikandi_last_check_at": now,
	})

	// Baseline pertama: catat semua surat yang sudah ada tanpa mengirim WA (anti-banjir).
	if !cfg.BaselineDone {
		for _, n := range list {
			_ = e.Store.RecordLetter(&storage.ProcessedLetter{
				SrikandiID: n.ID,
				NaskahID:   n.NaskahID,
				NomorSurat: n.Nomor,
				Perihal:    n.Hal,
				Pengirim:   n.Pengirim,
				Instansi:   n.Instansi,
				Sifat:      n.Sifat,
				Route:      "baseline",
				Status:     "baseline",
			})
		}
		_ = e.Store.UpdateSetting(map[string]any{"baseline_done": true})
		msg := fmt.Sprintf("Baseline selesai: %d surat lama dicatat tanpa dikirim ke WA", len(list))
		e.Store.AddLog("srikandi", "info", msg)
		return msg, nil
	}

	keywords := parser.ParseKeywordList(cfg.SensitiveKeywords)
	sentCount := 0

	// Iterasi dari yang paling lama ke terbaru agar urutan masuk grup rapi.
	for i := len(list) - 1; i >= 0; i-- {
		n := list[i]
		done, err := e.Store.IsProcessed(n.ID)
		if err != nil || done {
			continue
		}
		if e.processOne(ctx, cfg, cli, n, keywords) {
			sentCount++
		}
	}

	summary := fmt.Sprintf("Polling selesai (%d naskah diperiksa, %d baru dikirim)", len(list), sentCount)
	if sentCount > 0 {
		e.Store.AddLog("srikandi", "info", summary)
	}
	return summary, nil
}

func (e *Engine) processOne(ctx context.Context, cfg *storage.AppSetting, cli *srikandi.Client, n srikandi.Naskah, keywords []string) bool {
	sens := parser.FilterSensitive(n.Hal, n.Sifat, keywords)
	rec := &storage.ProcessedLetter{
		SrikandiID: n.ID,
		NaskahID:   n.NaskahID,
		NomorSurat: n.Nomor,
		Perihal:    n.Hal,
		Pengirim:   n.Pengirim,
		Instansi:   n.Instansi,
		Sifat:      n.Sifat,
		Route:      sens.Route,
	}

	if sens.IsSensitive {
		parsed := parser.ParseSurat(n.Hal, n.Sifat, "", keywords)
		text := FormatSensitiveMessage(cfg.KopPesan, n, parsed)

		var employees []storage.Employee
		if cfg.PrivateSendToEmployeeEnabled {
			employees, _ = e.Store.ListActiveEmployees()
		}

		// Unduh PDF jika diperlukan: untuk lampiran WA atau jika pencarian karyawan di perihal belum cocok.
		var pdfBytes []byte
		var pdfText string
		needPDFForMatch := cfg.PrivateSendToEmployeeEnabled && len(MatchEmployees(n.Hal, employees)) == 0
		if cfg.SendPDFAttachment || needPDFForMatch {
			if data, bErr := cli.Berkas(ctx, n); bErr == nil && len(data) > 0 {
				pdfBytes = data
				if needPDFForMatch {
					if txt, tErr := parser.ExtractTextFromPDF(ctx, data); tErr == nil {
						pdfText = txt
					} else {
						e.Store.AddLog("srikandi", "warn", "Ekstrak teks PDF privat gagal untuk pencocokan karyawan: "+tErr.Error())
					}
				}
			} else if bErr != nil && needPDFForMatch {
				e.Store.AddLog("srikandi", "warn", "Unduh PDF privat gagal untuk pencocokan karyawan: "+bErr.Error())
			}
		}

		resolved := ResolvePrivateTargets(cfg, n.Hal, pdfText, employees)
		if len(resolved.Targets) == 0 {
			rec.Status = "skipped"
			rec.ErrorMsg = resolved.SkipReason
			_ = e.Store.RecordLetter(rec)
			e.Store.AddLog("wa", "warn", fmt.Sprintf("Surat privat dilewati (%s): %s", resolved.SkipReason, n.Hal))
			return false
		}

		var attachments []wa.Media
		sendText := text
		if cfg.SendPDFAttachment && len(pdfBytes) > 0 {
			attachments = append(attachments, wa.Media{
				Kind:     "document",
				Data:     pdfBytes,
				Mime:     "application/pdf",
				FileName: safeFilename(firstNonEmpty(n.Hal, parsed.Judul)),
				Caption:  text,
			})
			sendText = ""
		}

		if err := e.WA.Send(ctx, resolved.Targets, sendText, "srk-"+n.ID, attachments...); err != nil {
			rec.Status = "failed"
			rec.Targets = strings.Join(resolved.Targets, ",")
			rec.ErrorMsg = err.Error()
			_ = e.Store.RecordLetter(rec)
			e.Store.AddLog("wa", "error", "Gagal kirim surat privat ke ["+rec.Targets+"]: "+err.Error())
			return false
		}

		rec.Status = "sent"
		rec.Targets = strings.Join(resolved.Targets, ",")
		_ = e.Store.RecordLetter(rec)

		var empNames []string
		for _, emp := range resolved.MatchedEmployees {
			empNames = append(empNames, emp.Name)
		}
		logMsg := fmt.Sprintf("Surat privat terkirim ke %d tujuan (%s): %s", len(resolved.Targets), rec.Targets, n.Hal)
		if len(empNames) > 0 {
			logMsg += fmt.Sprintf(" [karyawan cocok via %s: %s]", resolved.MatchedIn, strings.Join(empNames, ", "))
		}
		e.Store.AddLog("wa", "info", logMsg)
		return true
	}

	// Jalur umum (Grup WA): unduh PDF -> ekstrak teks -> parse Regex -> kirim WA.
	target := strings.TrimSpace(cfg.GroupJID)
	if target == "" {
		rec.Status = "failed"
		rec.ErrorMsg = "JID Grup WA belum dipilih"
		_ = e.Store.RecordLetter(rec)
		e.Store.AddLog("wa", "warn", "Surat umum dilewati: JID Grup WA kosong ("+n.Hal+")")
		return false
	}

	var pdfBytes []byte
	var pdfText string
	if data, err := cli.Berkas(ctx, n); err == nil {
		pdfBytes = data
		if txt, tErr := parser.ExtractTextFromPDF(ctx, data); tErr == nil {
			pdfText = txt
		} else {
			e.Store.AddLog("srikandi", "warn", "Ekstrak teks PDF gagal (fallback metadata): "+tErr.Error())
		}
	} else {
		e.Store.AddLog("srikandi", "warn", "Unduh PDF gagal (fallback metadata): "+err.Error())
	}

	parsed := parser.ParseSurat(n.Hal, n.Sifat, pdfText, keywords)
	text := FormatGroupMessage(cfg.KopPesan, n, parsed)

	var attachments []wa.Media
	sendText := text
	if cfg.SendPDFAttachment && len(pdfBytes) > 0 {
		attachments = append(attachments, wa.Media{
			Kind:     "document",
			Data:     pdfBytes,
			Mime:     "application/pdf",
			FileName: safeFilename(firstNonEmpty(parsed.Perihal, n.Hal, parsed.Judul)),
			Caption:  text,
		})
		sendText = "" // kirim 1 bubble saja: dokumen PDF + caption lengkap
	}

	if err := e.WA.Send(ctx, []string{target}, sendText, "srk-"+n.ID, attachments...); err != nil {
		rec.Status = "failed"
		rec.ErrorMsg = err.Error()
		_ = e.Store.RecordLetter(rec)
		e.Store.AddLog("wa", "error", "Gagal kirim notifikasi grup: "+err.Error())
		return false
	}
	rec.Status = "sent"
	_ = e.Store.RecordLetter(rec)
	return true
}

func (e *Engine) notifySessionExpired(ctx context.Context, cfg *storage.AppSetting) {
	if strings.TrimSpace(cfg.AdminPhone) == "" || !e.WA.Configured() {
		return
	}
	if time.Since(e.lastAlertAt) < alertCooldown {
		return
	}
	if err := e.WA.Send(ctx, []string{cfg.AdminPhone}, FormatSessionExpiredAlert(cfg.KopPesan), "srk-expired"); err == nil {
		e.lastAlertAt = time.Now()
		e.Store.AddLog("wa", "warn", "Peringatan sesi SRIKANDI habis dikirim ke WA Admin")
	}
}

func inQuietHours(now time.Time, startStr, endStr string) bool {
	sMin, ok1 := parseHHMM(startStr)
	eMin, ok2 := parseHHMM(endStr)
	if !ok1 || !ok2 || sMin == eMin {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if sMin < eMin {
		return cur >= sMin && cur < eMin
	}
	return cur >= sMin || cur < eMin
}

func parseHHMM(s string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
