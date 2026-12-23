package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "golang.org/x/crypto/x509roots/fallback"
)

type config struct {
	addr      string
	secret    string
	dataDir   string
	device    string
	gapMin    time.Duration
	gapMax    time.Duration
	perHour   int
	perTarget int
	maxAge    time.Duration
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return def
}

func loadConfig() config {
	return config{
		addr:      env("WA_ADDR", ":8080"),
		secret:    os.Getenv("WA_SECRET"),
		dataDir:   env("WA_DATA", "./data"),
		device:    env("WA_DEVICE_NAME", "SIPESAT"),
		gapMin:    time.Duration(envInt("WA_GAP_MIN_MS", 3500)) * time.Millisecond,
		gapMax:    time.Duration(envInt("WA_GAP_MAX_MS", 8000)) * time.Millisecond,
		perHour:   envInt("WA_PER_HOUR", 120),
		perTarget: envInt("WA_PER_TARGET_HOUR", 40),
		maxAge:    time.Duration(envInt("WA_MAX_AGE_MIN", 360)) * time.Minute,
	}
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[wa-gateway] ")
	cfg := loadConfig()

	if len(os.Args) > 1 && os.Args[1] == "health" {
		port := cfg.addr[strings.LastIndex(cfg.addr, ":"):]
		res, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1" + port + "/healthz")
		if err != nil || res.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(cfg.secret) < 16 {
		log.Fatal("WA_SECRET wajib diisi (minimal 16 karakter).")
	}
	if err := os.MkdirAll(cfg.dataDir, 0o700); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	gw, err := newGateway(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	q := newQueue(cfg, gw)
	q.cleanOrphans()
	go q.run(ctx)

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           routes(cfg, gw, q),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sh)
	}()
	log.Printf("siap di %s", cfg.addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	q.save()
	gw.close()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func readJSON(r *http.Request, v any) error { return readJSONLimit(r, v, 64<<10) }

func readJSONLimit(r *http.Request, v any, limit int64) error {
	r.Body = http.MaxBytesReader(nil, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return errors.New("JSON tidak valid")
	}
	return nil
}

func authed(secret string, next http.HandlerFunc) http.HandlerFunc {
	want := []byte("Bearer " + secret)
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			fail(w, http.StatusUnauthorized, "tidak diizinkan")
			return
		}
		next(w, r)
	}
}

func routes(cfg config, gw *gateway, q *queue) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })

	mux.HandleFunc("GET /status", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		session := map[string]any{"state": "off"}
		if gw != nil {
			session = gw.status()
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": map[string]any{
			"session":  session,
			"queue":    q.stats(),
			"features": []string{"groups", "media"},
		}})
	}))

	mux.HandleFunc("POST /connect", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		if err := gw.connect(); err != nil {
			fail(w, 409, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": gw.status()})
	}))

	mux.HandleFunc("POST /pair", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Phone string `json:"phone"`
		}
		if err := readJSON(r, &b); err != nil {
			fail(w, 400, err.Error())
			return
		}
		phone, ok := normalizePhone(b.Phone)
		if !ok {
			fail(w, 400, "Nomor WhatsApp tidak valid.")
			return
		}
		code, err := gw.pair(r.Context(), phone)
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": map[string]any{"code": code}})
	}))

	mux.HandleFunc("POST /logout", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		gw.logout(r.Context())
		writeJSON(w, 200, map[string]any{"ok": true, "data": gw.status()})
	}))

	mux.HandleFunc("POST /check", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Phone string `json:"phone"`
		}
		if err := readJSON(r, &b); err != nil {
			fail(w, 400, err.Error())
			return
		}
		phone, ok := normalizePhone(b.Phone)
		if !ok {
			fail(w, 400, "Nomor WhatsApp tidak valid.")
			return
		}
		_, exists, err := gw.resolve(r.Context(), phone)
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": map[string]any{"phone": phone, "exists": exists}})
	}))

	mux.HandleFunc("GET /groups", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		groups, err := gw.groups(r.Context(), r.URL.Query().Get("refresh") == "1")
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": groups})
	}))

	mux.HandleFunc("POST /send", authed(cfg.secret, func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			To    []string  `json:"to"`
			Text  string    `json:"text"`
			Key   string    `json:"key"`
			Media []mediaIn `json:"media"`
		}
		if err := readJSONLimit(r, &b, maxSendBody); err != nil {
			fail(w, 400, "JSON tidak valid atau lampiran terlalu besar")
			return
		}
		res, err := q.enqueue(b.To, b.Text, b.Key, b.Media...)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "data": res})
	}))

	return mux
}
