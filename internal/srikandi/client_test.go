package srikandi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseKodeSambung(t *testing.T) {
	payload := `{"v":1,"t":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.sampletoken12345","q":{"user_id":"101","group_role":"admin","organisasi_id":"202"}}`
	kode := "SLTSK1." + base64.RawURLEncoding.EncodeToString([]byte(payload))

	got, err := ParseKodeSambung(kode)
	if err != nil {
		t.Fatalf("ParseKodeSambung error: %v", err)
	}
	if got.Param.UserID != "101" || got.Param.OrganisasiID != "202" {
		t.Fatalf("unexpected param: %+v", got.Param)
	}
	if !strings.HasPrefix(got.Token, "eyJ") {
		t.Fatalf("unexpected token: %q", got.Token)
	}

	if _, err := ParseKodeSambung("INVALID.abc"); err == nil {
		t.Fatalf("expected error for invalid prefix")
	}
}

func TestNaskahMasukAutoRefreshAndBerkas(t *testing.T) {
	refreshed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/auth/refresh"):
			refreshed = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"result": map[string]any{
					"authorization": map[string]any{"token": "new-fresh-token-1234567890abcdef"},
				},
			})
		case strings.Contains(r.URL.Path, "naskah-masuk/get-content-file-v2"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.4\nhello world"))
		case strings.Contains(r.URL.Path, "naskah-dinas/naskah-masuk"):
			if r.Header.Get("Authorization") != "Bearer new-fresh-token-1234567890abcdef" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"message":"Token kadaluarsa"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"result": map[string]any{
					"data": []map[string]any{
						{
							"id":                "nm-1",
							"naskah_id":         "nd-1",
							"nomor":             "005/123/DISKOMINFO",
							"hal":               "Undangan Rapat Koordinasi",
							"instansi_pengirim": "Dinas Kominfo",
							"sifat":             "Biasa",
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	oldUser, oldNM := UserAPI, NMAPI
	UserAPI = srv.URL + "/user/api/"
	NMAPI = srv.URL + "/naskah-masuk/api/"
	defer func() { UserAPI, NMAPI = oldUser, oldNM }()

	var savedToken string
	cli := NewClient("old-expired-token-1234567890", Param{UserID: "1", OrganisasiID: "2"}, func(tok string) {
		savedToken = tok
	})

	list, err := cli.NaskahMasuk(context.Background(), 10)
	if err != nil {
		t.Fatalf("NaskahMasuk error: %v", err)
	}
	if !refreshed || savedToken != "new-fresh-token-1234567890abcdef" {
		t.Fatalf("expected refresh callback, got refreshed=%v saved=%q", refreshed, savedToken)
	}
	if len(list) != 1 || list[0].Nomor != "005/123/DISKOMINFO" {
		t.Fatalf("unexpected list: %+v", list)
	}

	pdf, err := cli.Berkas(context.Background(), list[0])
	if err != nil {
		t.Fatalf("Berkas error: %v", err)
	}
	if !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("expected PDF bytes, got %q", string(pdf))
	}
}
