package wa

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client memanggil layanan internal wa_gateway dengan Authorization: Bearer WA_SECRET.
type Client struct {
	BaseURL string
	Secret  string
	http    *http.Client
}

// Media adalah lampiran dokumen/gambar yang dikirim ke wa_gateway.
type Media struct {
	Kind     string // document | image
	Data     []byte
	Mime     string
	FileName string
	Caption  string
}

// GroupInfo adalah ringkasan grup WA dari endpoint GET /groups.
type GroupInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Members    int    `json:"members"`
	AdminsOnly bool   `json:"adminsOnly"`
	IsAdmin    bool   `json:"isAdmin"`
	CanSend    bool   `json:"canSend"`
}

func NewClient(baseURL, secret string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Secret:  secret,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Configured() bool {
	return c != nil && c.BaseURL != "" && len(c.Secret) >= 16
}

func (c *Client) call(ctx context.Context, method, path string, body any, out any) error {
	if !c.Configured() {
		return errors.New("WA_URL atau WA_SECRET belum dikonfigurasi")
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
	req.Header.Set("Authorization", "Bearer "+c.Secret)

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("wa_gateway tidak dapat dihubungi: %w", err)
	}
	defer res.Body.Close()

	var env struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
		return fmt.Errorf("respons wa_gateway tidak valid (HTTP %d)", res.StatusCode)
	}
	if !env.OK {
		if env.Error != "" {
			return errors.New(env.Error)
		}
		return fmt.Errorf("wa_gateway menjawab HTTP %d", res.StatusCode)
	}
	if out != nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return nil
}

func (c *Client) Status(ctx context.Context) (map[string]any, error) {
	var data map[string]any
	err := c.call(ctx, http.MethodGet, "/status", nil, &data)
	return data, err
}

func (c *Client) Connect(ctx context.Context) (map[string]any, error) {
	var data map[string]any
	err := c.call(ctx, http.MethodPost, "/connect", nil, &data)
	return data, err
}

func (c *Client) Pair(ctx context.Context, phone string) (string, error) {
	var data struct {
		Code string `json:"code"`
	}
	err := c.call(ctx, http.MethodPost, "/pair", map[string]string{"phone": phone}, &data)
	return data.Code, err
}

func (c *Client) Logout(ctx context.Context) error {
	return c.call(ctx, http.MethodPost, "/logout", nil, nil)
}

func (c *Client) Groups(ctx context.Context, refresh bool) ([]GroupInfo, error) {
	path := "/groups"
	if refresh {
		path += "?refresh=1"
	}
	var out []GroupInfo
	err := c.call(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (c *Client) Send(ctx context.Context, to []string, text, key string, media ...Media) error {
	type mediaPayload struct {
		Kind     string `json:"kind"`
		Data     string `json:"data"`
		Mime     string `json:"mime"`
		FileName string `json:"filename"`
		Caption  string `json:"caption"`
	}
	mp := make([]mediaPayload, 0, len(media))
	for _, m := range media {
		mp = append(mp, mediaPayload{
			Kind:     m.Kind,
			Data:     base64.StdEncoding.EncodeToString(m.Data),
			Mime:     m.Mime,
			FileName: m.FileName,
			Caption:  m.Caption,
		})
	}
	payload := map[string]any{
		"to":    to,
		"text":  text,
		"key":   key,
		"media": mp,
	}
	return c.call(ctx, http.MethodPost, "/send", payload, nil)
}
