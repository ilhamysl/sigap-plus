package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go-srikandi/internal/config"
)

func TestBasicAuthAndInternalSecret(t *testing.T) {
	srv := NewServer(&config.Config{
		AdminUsername:     "admin",
		AdminPassword:     "secret-pass",
		InternalAPISecret: "internal-secret-min-16-chars",
	}, nil)

	protected := srv.basicAuth(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	t.Run("tanpa kredensial ditolak 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		rec := httptest.NewRecorder()
		protected(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("basic auth valid diizinkan", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		req.SetBasicAuth("admin", "secret-pass")
		rec := httptest.NewRecorder()
		protected(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
	})

	t.Run("X-Internal-Secret valid diizinkan tanpa basic auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		req.Header.Set("X-Internal-Secret", "internal-secret-min-16-chars")
		rec := httptest.NewRecorder()
		protected(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
	})

	t.Run("X-Internal-Secret salah ditolak 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		req.Header.Set("X-Internal-Secret", "wrong-secret-value-here")
		rec := httptest.NewRecorder()
		protected(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("secret terlalu pendek (<16 char) diabaikan", func(t *testing.T) {
		shortSrv := NewServer(&config.Config{
			AdminUsername:     "admin",
			AdminPassword:     "secret-pass",
			InternalAPISecret: "pendek",
		}, nil)
		h := shortSrv.basicAuth(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		req.Header.Set("X-Internal-Secret", "pendek")
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}
