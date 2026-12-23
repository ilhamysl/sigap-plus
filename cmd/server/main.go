package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go-srikandi/internal/config"
	"go-srikandi/internal/crypto"
	"go-srikandi/internal/engine"
	"go-srikandi/internal/storage"
	"go-srikandi/internal/wa"
	"go-srikandi/internal/web"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[go-srikandi] ")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	box, err := crypto.NewBox(cfg.EncryptionKey)
	if err != nil {
		log.Fatal(err)
	}

	store, err := storage.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("berhasil terhubung ke PostgreSQL & auto-migrate selesai")

	waCli := wa.NewClient(cfg.WAURL, cfg.WASecret)
	eng := engine.New(store, box, waCli)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	eng.Start(ctx)

	webSrv := web.NewServer(cfg, eng)
	httpSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           webSrv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(sh)
	}()

	log.Printf("Web Admin UI berjalan di http://0.0.0.0:%s", cfg.Port)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
