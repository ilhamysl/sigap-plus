package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
)

type gateway struct {
	cfg       config
	ctx       context.Context
	container *sqlstore.Container
	logger    waLog.Logger

	mu        sync.Mutex
	cli       *whatsmeow.Client
	state     string
	qr        string
	qrExpires time.Time
	lastError string
	since     time.Time
	phone     string
	name      string
	wake      chan struct{}

	jidCache sync.Map

	groupMu   sync.Mutex
	groupList []groupInfo
	groupAt   time.Time
}

type jidEntry struct {
	jid    types.JID
	exists bool
	at     time.Time
}

func newGateway(ctx context.Context, cfg config) (*gateway, error) {
	dsn := "file:" + filepath.Join(cfg.dataDir, "wa.db") + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	logger := waLog.Stdout("wa", env("WA_LOG_LEVEL", "WARN"), false)
	container := sqlstore.NewWithDB(db, "sqlite3", logger.Sub("db"))
	if err := container.Upgrade(ctx); err != nil {
		return nil, fmt.Errorf("basis data sesi: %w", err)
	}

	store.DeviceProps.Os = &cfg.device
	refreshVersion(ctx)

	gw := &gateway{cfg: cfg, ctx: ctx, container: container, logger: logger, state: "off", wake: make(chan struct{}, 1)}
	dev, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}
	if dev.ID != nil {
		gw.mu.Lock()
		gw.startClient(dev)
		gw.state = "connecting"
		gw.mu.Unlock()
		go func() {
			if err := gw.cli.Connect(); err != nil {
				gw.setError(err)
			}
		}()
	}
	return gw, nil
}

func refreshVersion(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	v, err := whatsmeow.GetLatestVersion(c, &http.Client{Timeout: 10 * time.Second})
	if err != nil {
		log.Printf("versi WhatsApp Web tidak terbaca (%v); memakai versi bawaan", err)
		return
	}
	store.SetWAVersion(*v)
}

func (gw *gateway) startClient(dev *store.Device) {
	cli := whatsmeow.NewClient(dev, gw.logger.Sub("client"))
	cli.EnableAutoReconnect = true
	cli.ManualHistorySyncDownload = true
	cli.AddEventHandler(gw.onEvent)
	gw.cli = cli
}

func (gw *gateway) onEvent(evt any) {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	switch e := evt.(type) {
	case *events.Connected:
		if gw.cli != nil && gw.cli.Store.ID != nil {
			gw.state, gw.qr, gw.lastError = "connected", "", ""
			gw.since = time.Now()
			gw.phone = gw.cli.Store.ID.User
			gw.name = gw.cli.Store.PushName
			select {
			case gw.wake <- struct{}{}:
			default:
			}
		}
	case *events.PairSuccess:
		gw.state, gw.qr = "connecting", ""
		gw.phone = e.ID.User
		gw.name = e.BusinessName
	case *events.Disconnected, *events.KeepAliveTimeout:
		if gw.state == "connected" {
			gw.state = "connecting"
		}
	case *events.LoggedOut:
		gw.state, gw.lastError = "logged_out", "Perangkat dikeluarkan dari WhatsApp di ponsel. Tautkan ulang."
		gw.resetLocked()
	case *events.StreamReplaced:
		gw.state, gw.lastError = "error", "Sesi yang sama dibuka di tempat lain."
	case *events.TemporaryBan:
		gw.state, gw.lastError = "banned", e.String()
	case *events.ClientOutdated:
		gw.state, gw.lastError = "error", "Versi klien WhatsApp usang. Mulai ulang layanan."
		go refreshVersion(gw.ctx)
	case *events.ConnectFailure:
		gw.lastError = fmt.Sprintf("Gagal tersambung (%v)", e.Reason)
	}
}

func (gw *gateway) resetLocked() {
	cli := gw.cli
	gw.cli, gw.qr, gw.phone, gw.name = nil, "", "", ""
	gw.jidCache.Clear()
	go gw.clearGroups()
	if cli != nil {
		go func() {
			cli.Disconnect()
			if cli.Store.ID != nil {
				_ = cli.Store.Delete(context.Background())
			}
		}()
	}
}

func (gw *gateway) setError(err error) {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	gw.lastError = err.Error()
	if gw.state == "starting" || gw.state == "qr" {
		gw.state = "error"
	}
}

func (gw *gateway) ready() bool {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	return gw.state == "connected" && gw.cli != nil && gw.cli.IsLoggedIn()
}

func (gw *gateway) client() *whatsmeow.Client {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	return gw.cli
}

func (gw *gateway) connect() error {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	switch gw.state {
	case "connected", "connecting", "starting", "qr":
		return nil
	case "banned":
		return errors.New("Nomor sedang diblokir sementara oleh WhatsApp.")
	}
	if gw.cli != nil {
		gw.resetLocked()
	}
	gw.startClient(gw.container.NewDevice())
	ch, err := gw.cli.GetQRChannel(gw.ctx)
	if err != nil {
		return err
	}
	gw.state, gw.lastError = "starting", ""
	cli := gw.cli
	go func() {
		if err := cli.Connect(); err != nil {
			gw.setError(err)
		}
	}()
	go gw.watchQR(cli, ch)
	return nil
}

func (gw *gateway) watchQR(cli *whatsmeow.Client, ch <-chan whatsmeow.QRChannelItem) {
	for item := range ch {
		gw.mu.Lock()
		if gw.cli != cli {
			gw.mu.Unlock()
			continue
		}
		switch item.Event {
		case "code":
			gw.state, gw.qr, gw.qrExpires = "qr", item.Code, time.Now().Add(item.Timeout)
		case "success":
			gw.state, gw.qr = "connecting", ""
		case "timeout":
			gw.state, gw.qr, gw.lastError = "off", "", "Waktu menautkan habis. Tekan Hubungkan lagi."
			gw.resetLocked()
		default:
			msg := item.Event
			if item.Error != nil {
				msg = item.Error.Error()
			}
			gw.state, gw.qr, gw.lastError = "error", "", "Penautan gagal: "+msg
			gw.resetLocked()
		}
		gw.mu.Unlock()
	}
}

func (gw *gateway) pair(ctx context.Context, phone string) (string, error) {
	if err := gw.connect(); err != nil {
		return "", err
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		gw.mu.Lock()
		state, cli := gw.state, gw.cli
		gw.mu.Unlock()
		if state == "qr" && cli != nil {
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			code, err := cli.PairPhone(c, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
			if err != nil {
				return "", fmt.Errorf("Kode pairing gagal dibuat: %v", err)
			}
			return code, nil
		}
		if state == "connected" || state == "connecting" {
			return "", errors.New("WhatsApp sudah tertaut.")
		}
		if state == "error" || state == "off" || time.Now().After(deadline) {
			return "", errors.New("Koneksi ke WhatsApp belum siap. Coba lagi.")
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func (gw *gateway) logout(ctx context.Context) {
	gw.mu.Lock()
	cli := gw.cli
	gw.mu.Unlock()
	if cli != nil && cli.IsLoggedIn() {
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := cli.Logout(c); err != nil {
			log.Printf("logout: %v", err)
		}
		cancel()
	}
	gw.mu.Lock()
	gw.state, gw.lastError = "off", ""
	gw.resetLocked()
	gw.mu.Unlock()
}

func (gw *gateway) close() {
	if cli := gw.client(); cli != nil {
		cli.Disconnect()
	}
	_ = gw.container.Close()
}

func (gw *gateway) resolve(ctx context.Context, phone string) (types.JID, bool, error) {
	if v, ok := gw.jidCache.Load(phone); ok {
		if e := v.(jidEntry); time.Since(e.at) < 24*time.Hour {
			return e.jid, e.exists, nil
		}
	}
	cli := gw.client()
	if cli == nil || !gw.ready() {
		return types.JID{}, false, errors.New("WhatsApp belum tersambung.")
	}
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := cli.IsOnWhatsApp(c, []string{"+" + phone})
	if err != nil {
		return types.JID{}, false, err
	}
	e := jidEntry{at: time.Now()}
	if len(res) > 0 && res[0].IsIn {
		e.jid, e.exists = res[0].JID, true
	}
	gw.jidCache.Store(phone, e)
	return e.jid, e.exists, nil
}

func (gw *gateway) status() map[string]any {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	out := map[string]any{"state": gw.state, "lastError": gw.lastError, "device": gw.cfg.device}
	if gw.phone != "" {
		out["phone"] = gw.phone
		out["name"] = gw.name
	}
	if !gw.since.IsZero() && gw.state == "connected" {
		out["since"] = gw.since.UTC().Format(time.RFC3339)
	}
	if gw.state == "qr" && gw.qr != "" {
		if png, err := qrcode.Encode(gw.qr, qrcode.Medium, 264); err == nil {
			out["qr"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
			out["qrExpires"] = gw.qrExpires.UTC().Format(time.RFC3339)
		}
	}
	return out
}
