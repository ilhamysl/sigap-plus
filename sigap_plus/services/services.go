package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Services struct {
	Sipesat *SipesatClient
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Sipesat: NewSipesatClient(
			env.String("SIPESAT_API_URL", "http://gosrikandi_app:8080"),
			env.String("INTERNAL_API_SECRET", ""),
			env.String("SIPESAT_BASIC_USER", ""),
			env.String("SIPESAT_BASIC_PASS", ""),
			env.String("SIPESAT_PUBLIC_URL", "https://sipesat.jagoanlupa.xyz"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// RecordAudit menyimpan jejak aksi penting pengguna ke sigap_audit_logs.
func RecordAudit(r *web.Request, module, action, detail string) {
	u := models.CurrentUser(r)
	entry := models.AuditLog{
		Module:    module,
		Action:    action,
		Detail:    detail,
		IPAddress: r.IP(),
		CreatedAt: time.Now(),
	}
	if u != nil {
		id := u.ID
		entry.UserID = &id
		entry.UserName = u.Name
	} else {
		entry.UserName = "System"
	}
	_ = model.Create(r, &entry)
}

// SipesatClient berkomunikasi dengan engine gosrikandi_app melalui jaringan internal Docker.
type SipesatClient struct {
	BaseURL        string
	InternalSecret string
	BasicUser      string
	BasicPass      string
	PublicURL      string
	http           *http.Client
}

func NewSipesatClient(baseURL, secret, basicUser, basicPass, publicURL string) *SipesatClient {
	cleanBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if strings.EqualFold(cleanBase, "disabled") {
		cleanBase = ""
	}
	return &SipesatClient{
		BaseURL:        cleanBase,
		InternalSecret: strings.TrimSpace(secret),
		BasicUser:      strings.TrimSpace(basicUser),
		BasicPass:      strings.TrimSpace(basicPass),
		PublicURL:      strings.TrimRight(strings.TrimSpace(publicURL), "/"),
		http:           &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *SipesatClient) do(ctx context.Context, method, path string, body any, out any) error {
	if c == nil || c.BaseURL == "" {
		return errors.New("SIPESAT_API_URL belum dikonfigurasi")
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.InternalSecret != "" {
		req.Header.Set("X-Internal-Secret", c.InternalSecret)
	} else if c.BasicUser != "" {
		req.SetBasicAuth(c.BasicUser, c.BasicPass)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("engine SIPESAT tidak dapat dihubungi: %w", err)
	}
	defer res.Body.Close()

	var env struct {
		OK      bool            `json:"ok"`
		Data    json.RawMessage `json:"data"`
		Error   string          `json:"error"`
		Message string          `json:"message"`
		Count   int             `json:"count"`
		Code    string          `json:"code"`
	}
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("respons SIPESAT tidak valid (HTTP %d)", res.StatusCode)
	}
	if !env.OK {
		if env.Error != "" {
			return errors.New(env.Error)
		}
		return fmt.Errorf("SIPESAT menjawab HTTP %d", res.StatusCode)
	}
	if out != nil {
		if len(env.Data) > 0 && string(env.Data) != "null" {
			return json.Unmarshal(env.Data, out)
		}
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (c *SipesatClient) State(ctx context.Context) (map[string]any, error) {
	var data map[string]any
	err := c.do(ctx, http.MethodGet, "/api/state", nil, &data)
	return data, err
}

func (c *SipesatClient) SaveSettings(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/api/settings", payload, nil)
}

func (c *SipesatClient) SrikandiConnect(ctx context.Context, kode string) (int, error) {
	var res struct {
		Count int `json:"count"`
	}
	err := c.do(ctx, http.MethodPost, "/api/srikandi/connect", map[string]string{"kode": kode}, &res)
	return res.Count, err
}

func (c *SipesatClient) SrikandiDisconnect(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/api/srikandi/disconnect", nil, nil)
}

func (c *SipesatClient) SrikandiCheck(ctx context.Context) (string, error) {
	var res struct {
		Message string `json:"message"`
	}
	err := c.do(ctx, http.MethodPost, "/api/srikandi/check", nil, &res)
	return res.Message, err
}

func (c *SipesatClient) WAConnect(ctx context.Context) (map[string]any, error) {
	var res map[string]any
	err := c.do(ctx, http.MethodPost, "/api/wa/connect", nil, &res)
	return res, err
}

func (c *SipesatClient) WAPair(ctx context.Context, phone string) (string, error) {
	var res struct {
		Code string `json:"code"`
	}
	err := c.do(ctx, http.MethodPost, "/api/wa/pair", map[string]string{"phone": phone}, &res)
	return res.Code, err
}

func (c *SipesatClient) WALogout(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/api/wa/logout", nil, nil)
}

func (c *SipesatClient) WAGroups(ctx context.Context, refresh bool) ([]map[string]any, error) {
	path := "/api/wa/groups"
	if refresh {
		path += "?refresh=1"
	}
	var out []map[string]any
	err := c.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

type SipesatEmployee struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Aliases   string    `json:"aliases"`
	WANumber  string    `json:"wa_number"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *SipesatClient) ListEmployees(ctx context.Context) ([]SipesatEmployee, error) {
	var out []SipesatEmployee
	err := c.do(ctx, http.MethodGet, "/api/employees", nil, &out)
	return out, err
}

func (c *SipesatClient) CreateEmployee(ctx context.Context, payload map[string]any) error {
	return c.do(ctx, http.MethodPost, "/api/employees", payload, nil)
}

func (c *SipesatClient) UpdateEmployee(ctx context.Context, id int64, payload map[string]any) error {
	return c.do(ctx, http.MethodPut, fmt.Sprintf("/api/employees/%d", id), payload, nil)
}

func (c *SipesatClient) DeleteEmployee(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/employees/%d", id), nil, nil)
}

// ProcessedLetterRow adalah representasi read-only tabel processed_letters milik SIPESAT.
type ProcessedLetterRow struct {
	ID         int64     `json:"id"`
	SrikandiID string    `json:"srikandi_id"`
	NomorSurat string    `json:"nomor_surat"`
	Perihal    string    `json:"perihal"`
	Pengirim   string    `json:"pengirim"`
	Instansi   string    `json:"instansi"`
	Sifat      string    `json:"sifat"`
	Route      string    `json:"route"`
	Status     string    `json:"status"`
	Targets    *string   `json:"targets"`
	ErrorMsg   *string   `json:"error_msg"`
	CreatedAt  time.Time `json:"created_at"`
}

type DashboardStats struct {
	TodayCount     int `json:"today_count"`
	MonthCount     int `json:"month_count"`
	TotalLetters   int `json:"total_letters"`
	PrivateCount   int `json:"private_count"`
	ActiveEmpCount int `json:"active_emp_count"`
	TotalUsers     int `json:"total_users"`
}

// ReadDashboardStats membaca statistik langsung dari PostgreSQL secara read-only.
// Bila tabel SIPESAT belum terbentuk (mis. pada lingkungan unit test SQLite terisolasi),
// nilai statistik SIPESAT tetap aman bernilai 0 tanpa error.
func ReadDashboardStats(ctx context.Context) DashboardStats {
	var st DashboardStats
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	if n, err := db.Table("processed_letters").WhereNe("route", "baseline").WhereGe("created_at", startOfDay).Count(ctx); err == nil {
		st.TodayCount = n
	}
	if n, err := db.Table("processed_letters").WhereNe("route", "baseline").WhereGe("created_at", startOfMonth).Count(ctx); err == nil {
		st.MonthCount = n
	}
	if n, err := db.Table("processed_letters").Count(ctx); err == nil {
		st.TotalLetters = n
	}
	if n, err := db.Table("processed_letters").WhereEq("route", "personal").Count(ctx); err == nil {
		st.PrivateCount = n
	}
	if n, err := db.Table("employees").WhereEq("is_active", true).Count(ctx); err == nil {
		st.ActiveEmpCount = n
	}
	if n, err := model.Query[models.User]().Count(ctx); err == nil {
		st.TotalUsers = n
	}
	return st
}

// SearchProcessedLetters membaca daftar surat dari tabel processed_letters (read-only) dengan filter & pagination.
func SearchProcessedLetters(ctx context.Context, search, route, status, sifat string, page, perPage int) ([]ProcessedLetterRow, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 15
	}

	q := db.Table("processed_letters")
	if route != "" && route != "all" {
		q = q.WhereEq("route", route)
	}
	if status != "" && status != "all" {
		q = q.WhereEq("status", status)
	}
	if sifat != "" && sifat != "all" {
		q = q.WhereLike("sifat", "%"+sifat+"%", false)
	}
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + s + "%"
		q = q.WhereGroup(func(sub *db.Query) *db.Query {
			return sub.WhereLike("nomor_surat", like, false).
				OrWhereLike("perihal", like, false).
				OrWhereLike("instansi", like, false).
				OrWhereLike("pengirim", like, false)
		})
	}

	total, err := q.Count(ctx)
	if err != nil {
		return []ProcessedLetterRow{}, 0, err
	}
	rows, err := q.OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get[ProcessedLetterRow](ctx)
	if err != nil {
		return []ProcessedLetterRow{}, total, err
	}
	if rows == nil {
		rows = []ProcessedLetterRow{}
	}
	return rows, total, nil
}
