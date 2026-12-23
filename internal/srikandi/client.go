package srikandi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	srikandiOrigin = "https://srikandi.arsip.go.id"
	browserUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"
	maxPDFBytes    = 15 << 20 // 15 MB
)

// URL API SRIKANDI (variabel agar mudah diarahkan ke httptest server saat unit test).
var (
	UserAPI = "https://api.arsip.go.id/user/api/"
	NMAPI   = "https://api.arsip.go.id/naskah-masuk/api/"
)

// ErrSesiHabis menandakan token ditolak dan refresh gagal -> admin perlu sambung ulang via bookmarklet.
var ErrSesiHabis = errors.New("sesi SRIKANDI habis, perlu disambungkan ulang lewat Bookmarklet")

// Param adalah parameter akun SRIKANDI yang ditangkap dari permintaan Naskah Masuk.
type Param struct {
	UserID             string `json:"user_id"`
	GroupRole          string `json:"group_role"`
	OrganisasiID       string `json:"organisasi_id"`
	PublicOrganisasiID string `json:"public_organisasi_id,omitempty"`
}

// KodeSambung adalah struktur JSON di balik string "SLTSK1.<base64url>".
type KodeSambung struct {
	V     int    `json:"v"`
	Token string `json:"t"`
	Param Param  `json:"q"`
	Nama  string `json:"n,omitempty"`
}

// Naskah merepresentasikan satu item naskah masuk dari API SRIKANDI.
type Naskah struct {
	ID        string `json:"id"`
	NaskahID  string `json:"naskah_id,omitempty"`
	Nomor     string `json:"nomor"`
	Hal       string `json:"hal"`
	Tanggal   string `json:"tanggal"`
	Pengirim  string `json:"pengirim"`
	Instansi  string `json:"instansi"`
	Sifat     string `json:"sifat,omitempty"`
	Urgensi   string `json:"urgensi,omitempty"`
	Jenis     string `json:"jenis,omitempty"`
	SudahBaca bool   `json:"sudah_baca"`
}

// ParseKodeSambung membaca kode sambung berawalan "SLTSK1.".
func ParseKodeSambung(kode string) (*KodeSambung, error) {
	kode = strings.TrimSpace(kode)
	kode = strings.Trim(kode, "\"'` \n\r\t")
	raw, ok := strings.CutPrefix(kode, "SLTSK1.")
	if !ok {
		return nil, errors.New("kode sambung tidak dikenali (harus diawali SLTSK1.)")
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "="))
	if err != nil {
		return nil, errors.New("kode sambung rusak atau terpotong saat disalin")
	}
	var k KodeSambung
	if err := json.Unmarshal(b, &k); err != nil {
		return nil, errors.New("format JSON kode sambung tidak valid")
	}
	k.Token = strings.TrimSpace(strings.TrimPrefix(k.Token, "Bearer "))
	if len(k.Token) < 20 {
		return nil, errors.New("kode sambung tidak memuat token sesi; pastikan sudah login & membuka Naskah Masuk")
	}
	if k.Param.UserID == "" || k.Param.OrganisasiID == "" {
		return nil, errors.New("kode sambung belum memuat user_id/organisasi_id; buka menu Naskah Masuk lalu klik bookmarklet lagi")
	}
	return &k, nil
}

// Client adalah klien baca-saja untuk satu sesi akun SRIKANDI.
type Client struct {
	Token   string
	Param   Param
	OnToken func(newToken string)
	http    *http.Client
}

// NewClient membuat instance Client baru.
func NewClient(token string, p Param, onToken func(string)) *Client {
	return &Client{
		Token:   token,
		Param:   p,
		OnToken: onToken,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(ctx context.Context, method, u string, jsonBody []byte) (int, []byte, error) {
	var rd io.Reader
	if jsonBody != nil {
		rd = bytes.NewReader(jsonBody)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return 0, nil, err
	}
	if jsonBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", srikandiOrigin)
	req.Header.Set("Referer", srikandiOrigin+"/")
	req.Header.Set("User-Agent", browserUA)

	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("SRIKANDI tidak dapat dihubungi: %w", err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, maxPDFBytes+1))
	return res.StatusCode, b, nil
}

func tokenRejected(code int, body []byte) bool {
	if code == http.StatusUnauthorized || code == http.StatusForbidden {
		return true
	}
	low := strings.ToLower(string(body))
	return strings.Contains(low, "token kadaluarsa") ||
		strings.Contains(low, "token expired") ||
		strings.Contains(low, "unauthenticated")
}

// Refresh memperpanjang token lewat POST user/api/auth/refresh.
func (c *Client) Refresh(ctx context.Context) error {
	code, body, err := c.do(ctx, http.MethodPost, UserAPI+"auth/refresh", nil)
	if err != nil {
		return err
	}
	if code >= 400 {
		return ErrSesiHabis
	}
	var out struct {
		Result struct {
			Authorization struct {
				Token string `json:"token"`
			} `json:"authorization"`
		} `json:"result"`
	}
	if json.Unmarshal(body, &out) != nil || strings.TrimSpace(out.Result.Authorization.Token) == "" {
		return ErrSesiHabis
	}
	c.Token = strings.TrimSpace(out.Result.Authorization.Token)
	if c.OnToken != nil {
		c.OnToken(c.Token)
	}
	return nil
}

func (c *Client) listURL(rows int) string {
	q := url.Values{}
	q.Set("cursor", "null")
	q.Set("rows", strconv.Itoa(rows))
	q.Set("sortField", "")
	q.Set("sortOrder", "null")
	q.Set("search", "")
	q.Set("user_id", c.Param.UserID)
	q.Set("group_role", c.Param.GroupRole)
	q.Set("organisasi_id", c.Param.OrganisasiID)
	if c.Param.PublicOrganisasiID != "" {
		q.Set("public_organisasi_id", c.Param.PublicOrganisasiID)
	}
	for _, f := range []string{
		"tanggal", "nomor", "hal", "instansi_pengirim", "urgensi_naskah_nama",
		"is_urgensi", "status_send.status", "status_berkas", "status_tindak", "status_baca",
	} {
		q.Set("filters["+f+"][value]", "")
	}
	return NMAPI + "naskah-dinas/naskah-masuk?" + q.Encode()
}

// NaskahMasuk mengambil daftar naskah masuk terbaru (otomatis refresh 1x jika token kadaluarsa).
func (c *Client) NaskahMasuk(ctx context.Context, rows int) ([]Naskah, error) {
	if rows <= 0 || rows > 50 {
		rows = 20
	}
	u := c.listURL(rows)
	code, body, err := c.do(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if tokenRejected(code, body) {
		if err := c.Refresh(ctx); err != nil {
			return nil, err
		}
		if code, body, err = c.do(ctx, http.MethodGet, u, nil); err != nil {
			return nil, err
		}
		if tokenRejected(code, body) {
			return nil, ErrSesiHabis
		}
	}
	if code >= 400 {
		return nil, fmt.Errorf("SRIKANDI menjawab HTTP %d", code)
	}
	return parseNaskahList(body)
}

// Berkas mengunduh binary PDF naskah masuk via naskah-masuk/get-content-file-v2.
func (c *Client) Berkas(ctx context.Context, n Naskah) ([]byte, error) {
	var ids []string
	for _, id := range []string{n.NaskahID, n.ID} {
		if id != "" && (len(ids) == 0 || ids[0] != id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("naskah tidak memiliki ID")
	}

	u := NMAPI + "naskah-dinas/naskah-masuk/get-content-file-v2"
	var lastErr error = errors.New("berkas PDF tidak ditemukan")
	refreshed := false

	for i := 0; i < len(ids); i++ {
		payload, _ := json.Marshal(map[string]string{"id": ids[i]})
		code, data, err := c.do(ctx, http.MethodPost, u, payload)
		if err != nil {
			return nil, err
		}
		if tokenRejected(code, data) && !refreshed {
			refreshed = true
			if err := c.Refresh(ctx); err != nil {
				return nil, err
			}
			i--
			continue
		}
		if code < 400 && bytes.HasPrefix(data, []byte("%PDF")) {
			if len(data) > maxPDFBytes {
				return nil, fmt.Errorf("ukuran berkas PDF melebihi %d MB", maxPDFBytes>>20)
			}
			return data, nil
		}
		lastErr = fmt.Errorf("berkas PDF tidak tersedia (HTTP %d)", code)
	}
	return nil, lastErr
}

func parseNaskahList(body []byte) ([]Naskah, error) {
	var out struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, errors.New("respons SRIKANDI bukan JSON valid")
	}
	var wrap struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(out.Result, &wrap); err != nil || wrap.Data == nil {
		var arr []map[string]any
		if err2 := json.Unmarshal(out.Result, &arr); err2 != nil {
			return nil, errors.New("format daftar naskah SRIKANDI tidak dikenali")
		}
		wrap.Data = arr
	}

	list := make([]Naskah, 0, len(wrap.Data))
	for _, m := range wrap.Data {
		n := Naskah{
			ID:       pick(m, "id", "naskah_id", "tujuan_naskah_id"),
			NaskahID: pick(m, "naskah_id", "naskah_dinas_id"),
			Nomor:    pick(m, "nomor", "nomor_naskah", "no_surat"),
			Hal:      pick(m, "hal", "perihal"),
			Tanggal:  pick(m, "tanggal", "tgl_naskah", "created_at"),
			Pengirim: pick(m, "pengirim", "nama_pengirim", "jabatan_pengirim"),
			Instansi: pick(m, "instansi_pengirim", "instansi", "nama_instansi"),
			Sifat:    pick(m, "sifat", "sifat_naskah", "sifat_naskah_nama"),
			Urgensi:  pick(m, "urgensi_naskah_nama", "urgensi"),
			Jenis:    pick(m, "jenis_naskah_nama", "jenis"),
		}
		if n.ID == "" {
			n.ID = n.NaskahID
		}
		if n.ID == "" {
			continue
		}
		sb := strings.ToLower(pick(m, "status_baca"))
		n.SudahBaca = sb == "1" || sb == "true" || sb == "sudah dibaca"
		list = append(list, n)
	}
	return list, nil
}

func pick(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if s := strings.TrimSpace(t); s != "" {
				return s
			}
		case float64:
			if t != 0 {
				return strconv.FormatInt(int64(t), 10)
			}
		case bool:
			if t {
				return "true"
			}
		}
	}
	return ""
}
