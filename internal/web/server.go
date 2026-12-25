package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"go-srikandi/internal/config"
	"go-srikandi/internal/engine"
	"go-srikandi/internal/srikandi"
	"go-srikandi/internal/storage"
)

//go:embed templates/index.html
var templateFS embed.FS

// Server menyediakan Web Admin UI dan JSON API internal.
type Server struct {
	cfg *config.Config
	eng *engine.Engine
}

func NewServer(cfg *config.Config, eng *engine.Engine) *Server {
	return &Server{cfg: cfg, eng: eng}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	// Semua endpoint admin dilindungi HTTP Basic Auth.
	mux.HandleFunc("GET /", s.basicAuth(s.handleIndex))
	mux.HandleFunc("GET /api/state", s.basicAuth(s.handleState))
	mux.HandleFunc("POST /api/settings", s.basicAuth(s.handleSaveSettings))
	mux.HandleFunc("POST /api/srikandi/connect", s.basicAuth(s.handleSrikandiConnect))
	mux.HandleFunc("POST /api/srikandi/disconnect", s.basicAuth(s.handleSrikandiDisconnect))
	mux.HandleFunc("POST /api/srikandi/check", s.basicAuth(s.handleSrikandiCheck))
	mux.HandleFunc("POST /api/wa/connect", s.basicAuth(s.handleWAConnect))
	mux.HandleFunc("POST /api/wa/pair", s.basicAuth(s.handleWAPair))
	mux.HandleFunc("POST /api/wa/logout", s.basicAuth(s.handleWALogout))
	mux.HandleFunc("GET /api/wa/groups", s.basicAuth(s.handleWAGroups))
	mux.HandleFunc("GET /api/employees", s.basicAuth(s.handleListEmployees))
	mux.HandleFunc("POST /api/employees", s.basicAuth(s.handleCreateEmployee))
	mux.HandleFunc("PUT /api/employees/{id}", s.basicAuth(s.handleUpdateEmployee))
	mux.HandleFunc("DELETE /api/employees/{id}", s.basicAuth(s.handleDeleteEmployee))

	return mux
}

func (s *Server) basicAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if sec := s.cfg.InternalAPISecret; len(sec) >= 16 {
			hdr := r.Header.Get("X-Internal-Secret")
			if subtle.ConstantTimeCompare([]byte(hdr), []byte(sec)) == 1 {
				next(w, r)
				return
			}
		}
		u, p, ok := r.BasicAuth()
		uOK := subtle.ConstantTimeCompare([]byte(u), []byte(s.cfg.AdminUsername)) == 1
		pOK := subtle.ConstantTimeCompare([]byte(p), []byte(s.cfg.AdminPassword)) == 1
		if !ok || !uOK || !pOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="SIPESAT Admin"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	b, err := templateFS.ReadFile("templates/index.html")
	if err != nil {
		http.Error(w, "template tidak ditemukan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.eng.Store.GetSetting()
	if err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	letters, _ := s.eng.Store.ListLetters(40)
	logs, _ := s.eng.Store.ListLogs(50)

	var waStatus any
	var waErr string
	if s.eng.WA.Configured() {
		st, err := s.eng.WA.Status(r.Context())
		if err != nil {
			waErr = err.Error()
		} else {
			waStatus = st
		}
	} else {
		waErr = "WA_URL / WA_SECRET belum dikonfigurasi"
	}

	writeJSON(w, 200, map[string]any{
		"ok": true,
		"data": map[string]any{
			"setting":     cfg,
			"letters":     letters,
			"logs":        logs,
			"wa":          waStatus,
			"wa_error":    waErr,
			"bookmarklet": srikandi.BookmarkletHref(),
			"snippet":     srikandi.ConsoleSnippet,
		},
	})
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled                      bool   `json:"enabled"`
		PollIntervalMin              int    `json:"poll_interval_min"`
		QuietHoursEnabled            bool   `json:"quiet_hours_enabled"`
		QuietStart                   string `json:"quiet_start"`
		QuietEnd                     string `json:"quiet_end"`
		GroupJID                     string `json:"group_jid"`
		PersonalPhone                string `json:"personal_phone"`
		PrivateSendToPersonalEnabled bool   `json:"private_send_to_personal_enabled"`
		PrivateSendToEmployeeEnabled bool   `json:"private_send_to_employee_enabled"`
		AdminPhone                   string `json:"admin_phone"`
		SensitiveKeywords            string `json:"sensitive_keywords"`
		SendPDFAttachment            bool   `json:"send_pdf_attachment"`
		KopPesan                     string `json:"kop_pesan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "JSON tidak valid"})
		return
	}
	if body.PollIntervalMin < 1 {
		body.PollIntervalMin = 1
	}
	if body.PollIntervalMin > 120 {
		body.PollIntervalMin = 120
	}
	err := s.eng.Store.UpdateSetting(map[string]any{
		"enabled":                          body.Enabled,
		"poll_interval_min":                body.PollIntervalMin,
		"quiet_hours_enabled":              body.QuietHoursEnabled,
		"quiet_start":                      strings.TrimSpace(body.QuietStart),
		"quiet_end":                        strings.TrimSpace(body.QuietEnd),
		"group_jid":                        strings.TrimSpace(body.GroupJID),
		"personal_phone":                   strings.TrimSpace(body.PersonalPhone),
		"private_send_to_personal_enabled": body.PrivateSendToPersonalEnabled,
		"private_send_to_employee_enabled": body.PrivateSendToEmployeeEnabled,
		"admin_phone":                      strings.TrimSpace(body.AdminPhone),
		"sensitive_keywords":               strings.TrimSpace(body.SensitiveKeywords),
		"send_pdf_attachment":              body.SendPDFAttachment,
		"kop_pesan":                        strings.TrimSpace(body.KopPesan),
	})
	if err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.eng.Store.AddLog("system", "info", "Pengaturan disimpan dari Web Admin")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleSrikandiConnect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kode string `json:"kode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "JSON tidak valid"})
		return
	}
	count, err := s.eng.ConnectSrikandi(r.Context(), body.Kode)
	if err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "count": count})
}

func (s *Server) handleSrikandiDisconnect(w http.ResponseWriter, r *http.Request) {
	if err := s.eng.DisconnectSrikandi(); err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleSrikandiCheck(w http.ResponseWriter, r *http.Request) {
	msg, err := s.eng.CheckNow(r.Context())
	if err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "message": msg})
}

func (s *Server) handleWAConnect(w http.ResponseWriter, r *http.Request) {
	st, err := s.eng.WA.Connect(r.Context())
	if err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "data": st})
}

func (s *Server) handleWAPair(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "JSON tidak valid"})
		return
	}
	code, err := s.eng.WA.Pair(r.Context(), body.Phone)
	if err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "code": code})
}

func (s *Server) handleWALogout(w http.ResponseWriter, r *http.Request) {
	if err := s.eng.WA.Logout(r.Context()); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleWAGroups(w http.ResponseWriter, r *http.Request) {
	refresh := r.URL.Query().Get("refresh") == "1"
	groups, err := s.eng.WA.Groups(r.Context(), refresh)
	if err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "data": groups})
}

type employeePayload struct {
	Name     string `json:"name"`
	Aliases  string `json:"aliases"`
	WANumber string `json:"wa_number"`
	IsActive *bool  `json:"is_active"`
}

func validateEmployeePayload(p employeePayload) (*storage.Employee, string) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, "Nama karyawan wajib diisi"
	}
	waNorm, ok := engine.NormalizeWANumber(p.WANumber)
	if !ok {
		return nil, "Nomor WA karyawan tidak valid (contoh: 081234567890 atau 6281234567890)"
	}
	active := true
	if p.IsActive != nil {
		active = *p.IsActive
	}
	return &storage.Employee{
		Name:     name,
		Aliases:  strings.TrimSpace(p.Aliases),
		WANumber: waNorm,
		IsActive: active,
	}, ""
}

func parsePathUint(r *http.Request, key string) (uint, bool) {
	n, err := strconv.ParseUint(strings.TrimSpace(r.PathValue(key)), 10, 64)
	if err != nil || n == 0 {
		return 0, false
	}
	return uint(n), true
}

func (s *Server) handleListEmployees(w http.ResponseWriter, r *http.Request) {
	list, err := s.eng.Store.ListEmployees()
	if err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "data": list})
}

func (s *Server) handleCreateEmployee(w http.ResponseWriter, r *http.Request) {
	var body employeePayload
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "JSON tidak valid"})
		return
	}
	emp, errMsg := validateEmployeePayload(body)
	if errMsg != "" {
		writeJSON(w, 400, map[string]any{"ok": false, "error": errMsg})
		return
	}
	if err := s.eng.Store.CreateEmployee(emp); err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.eng.Store.AddLog("system", "info", "Karyawan ditambahkan: "+emp.Name+" ("+emp.WANumber+")")
	writeJSON(w, 201, map[string]any{"ok": true, "data": emp})
}

func (s *Server) handleUpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathUint(r, "id")
	if !ok {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "ID karyawan tidak valid"})
		return
	}
	var body employeePayload
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "JSON tidak valid"})
		return
	}
	emp, errMsg := validateEmployeePayload(body)
	if errMsg != "" {
		writeJSON(w, 400, map[string]any{"ok": false, "error": errMsg})
		return
	}
	if err := s.eng.Store.UpdateEmployee(id, emp); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "Data karyawan tidak ditemukan"})
			return
		}
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.eng.Store.AddLog("system", "info", "Data karyawan diperbarui: "+emp.Name+" ("+emp.WANumber+")")
	writeJSON(w, 200, map[string]any{"ok": true, "data": emp})
}

func (s *Server) handleDeleteEmployee(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathUint(r, "id")
	if !ok {
		writeJSON(w, 400, map[string]any{"ok": false, "error": "ID karyawan tidak valid"})
		return
	}
	if err := s.eng.Store.DeleteEmployee(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "Data karyawan tidak ditemukan"})
			return
		}
		writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.eng.Store.AddLog("system", "info", "Data karyawan dihapus (ID "+strconv.FormatUint(uint64(id), 10)+")")
	writeJSON(w, 200, map[string]any{"ok": true})
}
