package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

const (
	maxQueue    = 500
	maxTries    = 4
	dedupeFor   = 10 * time.Minute
	recentLimit = 40
)

type job struct {
	ID      string    `json:"id"`
	To      string    `json:"to"`
	Text    string    `json:"text"`
	Media   *jobMedia `json:"media,omitempty"`
	Key     string    `json:"key,omitempty"`
	Tries   int       `json:"tries"`
	Created time.Time `json:"created"`
	Next    time.Time `json:"next"`
	LastErr string    `json:"lastErr,omitempty"`
}

type result struct {
	At    time.Time `json:"at"`
	To    string    `json:"to"`
	Key   string    `json:"key,omitempty"`
	OK    bool      `json:"ok"`
	Error string    `json:"error,omitempty"`
}

type sender interface {
	ready() bool
	deliver(ctx context.Context, to string, msg outMsg) (permanent bool, err error)
	wakeup() <-chan struct{}
}

type queue struct {
	cfg  config
	gw   sender
	file string

	mu      sync.Mutex
	jobs    []*job
	seen    map[string]time.Time
	sentAt  []time.Time
	perTo   map[string][]time.Time
	recent  []result
	sent    int
	failed  int
	lastErr string
	kick    chan struct{}
	sleep   func(context.Context, time.Duration) bool
	expired []*job
}

func newQueue(cfg config, gw sender) *queue {
	q := &queue{
		cfg:    cfg,
		gw:     gw,
		file:   filepath.Join(cfg.dataDir, "queue.json"),
		seen:   map[string]time.Time{},
		perTo:  map[string][]time.Time{},
		recent: []result{},
		kick:   make(chan struct{}, 1),
		sleep:  sleepCtx,
	}
	if b, err := os.ReadFile(q.file); err == nil {
		_ = json.Unmarshal(b, &q.jobs)
	}
	return q
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func randBetween(a, b time.Duration) time.Duration {
	if b <= a {
		return a
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(b-a)))
	if err != nil {
		return a
	}
	return a + time.Duration(n.Int64())
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type enqueueResult struct {
	Queued   int      `json:"queued"`
	Messages int      `json:"messages"`
	Skipped  int      `json:"skipped"`
	Invalid  []string `json:"invalid,omitempty"`
	Pending  int      `json:"pending"`
}

func (q *queue) enqueue(to []string, text, key string, media ...mediaIn) (enqueueResult, error) {
	text = strings.TrimSpace(text)
	if text == "" && len(media) == 0 {
		return enqueueResult{}, errors.New("Pesan kosong.")
	}
	if utf8.RuneCountInString(text) > 3000 {
		return enqueueResult{}, errors.New("Pesan terlalu panjang (maks. 3000 karakter).")
	}
	if len(to) == 0 || len(to) > 100 {
		return enqueueResult{}, errors.New("Isi 1-100 tujuan (nomor atau grup).")
	}
	key = strings.TrimSpace(key)
	if len(key) > 120 {
		key = key[:120]
	}
	stored, err := q.storeMedia(media)
	if err != nil {
		return enqueueResult{}, err
	}
	now := time.Now()
	q.mu.Lock()
	defer q.mu.Unlock()
	for k, t := range q.seen {
		if now.Sub(t) > dedupeFor {
			delete(q.seen, k)
		}
	}
	var r enqueueResult
	done := map[string]bool{}
	for _, raw := range to {
		phone, _, ok := normalizeTarget(raw)
		if !ok {
			r.Invalid = append(r.Invalid, maskPhone(raw))
			continue
		}
		if done[phone] {
			continue
		}
		done[phone] = true
		if key != "" {
			if _, dup := q.seen[key+"|"+phone]; dup {
				r.Skipped++
				continue
			}
		}
		if len(q.jobs)+len(stored)+1 > maxQueue {
			return r, errors.New("Antrean WhatsApp penuh. Coba lagi nanti.")
		}
		if key != "" {
			q.seen[key+"|"+phone] = now
		}
		if text != "" {
			q.jobs = append(q.jobs, &job{ID: newID(), To: phone, Text: text, Key: key, Created: now, Next: now})
		}
		for _, m := range stored {
			q.jobs = append(q.jobs, &job{ID: newID(), To: phone, Media: m, Key: key, Created: now, Next: now})
		}
		r.Queued++
		r.Messages += len(stored)
		if text != "" {
			r.Messages++
		}
	}
	if r.Queued == 0 {
		for _, m := range stored {
			q.releaseMediaLocked(&job{Media: m})
		}
	}
	r.Pending = len(q.jobs)
	if r.Queued > 0 {
		q.saveLocked()
		select {
		case q.kick <- struct{}{}:
		default:
		}
	}
	return r, nil
}

func trimWindow(ts []time.Time, now time.Time) []time.Time {
	i := 0
	for i < len(ts) && now.Sub(ts[i]) > time.Hour {
		i++
	}
	return ts[i:]
}

func (q *queue) next(now time.Time) (*job, time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.sentAt = trimWindow(q.sentAt, now)
	wait := 30 * time.Second
	if len(q.sentAt) >= q.cfg.perHour {
		return nil, time.Hour - now.Sub(q.sentAt[0])
	}
	kept := q.jobs[:0]
	var pick *job
	for _, j := range q.jobs {
		if now.Sub(j.Created) > q.cfg.maxAge {
			q.recordLocked(j, false, "kedaluwarsa: WhatsApp tidak tersambung")
			q.expired = append(q.expired, j)
			continue
		}
		kept = append(kept, j)
		if pick != nil {
			continue
		}
		if j.Next.After(now) {
			if d := j.Next.Sub(now); d < wait {
				wait = d
			}
			continue
		}
		q.perTo[j.To] = trimWindow(q.perTo[j.To], now)
		if len(q.perTo[j.To]) >= q.cfg.perTarget {
			j.Next = q.perTo[j.To][0].Add(time.Hour)
			continue
		}
		pick = j
	}
	q.jobs = kept
	for _, j := range q.expired {
		q.releaseMediaLocked(j)
	}
	q.expired = q.expired[:0]
	return pick, wait
}

func (q *queue) finish(j *job, err error, permanent bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	if err == nil {
		q.sentAt = append(q.sentAt, now)
		q.perTo[j.To] = append(q.perTo[j.To], now)
		q.removeLocked(j)
		q.recordLocked(j, true, "")
	} else {
		j.Tries++
		j.LastErr = err.Error()
		if permanent || j.Tries >= maxTries {
			q.removeLocked(j)
			q.recordLocked(j, false, err.Error())
		} else {
			j.Next = now.Add(time.Duration(30<<j.Tries) * time.Second)
		}
	}
	q.saveLocked()
}

func (q *queue) removeLocked(j *job) {
	for i, x := range q.jobs {
		if x == j {
			q.jobs = append(q.jobs[:i], q.jobs[i+1:]...)
			q.releaseMediaLocked(j)
			return
		}
	}
}

func (q *queue) recordLocked(j *job, ok bool, errMsg string) {
	if ok {
		q.sent++
	} else {
		q.failed++
		q.lastErr = errMsg
	}
	q.recent = append([]result{{At: time.Now().UTC(), To: maskPhone(j.To), Key: j.Key, OK: ok, Error: errMsg}}, q.recent...)
	if len(q.recent) > recentLimit {
		q.recent = q.recent[:recentLimit]
	}
}

func (q *queue) run(ctx context.Context) {
	for ctx.Err() == nil {
		if !q.gw.ready() {
			select {
			case <-ctx.Done():
				return
			case <-q.gw.wakeup():
			case <-time.After(10 * time.Second):
				q.next(time.Now())
			}
			continue
		}
		j, wait := q.next(time.Now())
		if j == nil {
			select {
			case <-ctx.Done():
				return
			case <-q.kick:
			case <-time.After(wait):
			}
			continue
		}
		permanent, err := q.gw.deliver(ctx, j.To, outMsg{Text: j.Text, Media: j.Media})
		if err != nil {
			log.Printf("kirim ke %s gagal: %v", maskPhone(j.To), err)
		}
		q.finish(j, err, permanent)
		if !q.sleep(ctx, randBetween(q.cfg.gapMin, q.cfg.gapMax)) {
			return
		}
	}
}

func (q *queue) saveLocked() {
	b, err := json.Marshal(q.jobs)
	if err != nil {
		return
	}
	tmp := q.file + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, q.file)
	}
}

func (q *queue) save() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.saveLocked()
}

func (q *queue) stats() map[string]any {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	q.sentAt = trimWindow(q.sentAt, now)
	return map[string]any{
		"pending": len(q.jobs), "sent": q.sent, "failed": q.failed, "lastError": q.lastErr,
		"lastHour": len(q.sentAt), "perHour": q.cfg.perHour, "recent": q.recent,
	}
}

func (gw *gateway) wakeup() <-chan struct{} { return gw.wake }

func (gw *gateway) deliver(ctx context.Context, to string, msg outMsg) (bool, error) {
	var jid types.JID
	if isGroupTarget(to) {
		j, err := gw.groupJID(ctx, to)
		if err != nil {
			return errors.Is(err, errNotMember), err
		}
		jid = j
	} else {
		j, exists, err := gw.resolve(ctx, to)
		if err != nil {
			return false, err
		}
		if !exists {
			return true, errors.New("nomor tidak terdaftar di WhatsApp")
		}
		jid = j
	}
	cli := gw.client()
	if cli == nil {
		return false, errors.New("WhatsApp belum tersambung")
	}
	var out *waE2E.Message
	if msg.Media != nil {
		c, cancel := context.WithTimeout(ctx, 90*time.Second)
		m, err := gw.buildMedia(c, msg.Media)
		cancel()
		if err != nil {
			return false, err
		}
		out = m
	} else {
		_ = cli.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaText)
		typing := time.Duration(800+min(utf8.RuneCountInString(msg.Text)*25, 2500)) * time.Millisecond
		if !sleepCtx(ctx, randBetween(typing, typing+700*time.Millisecond)) {
			return false, ctx.Err()
		}
		_ = cli.SendChatPresence(ctx, jid, types.ChatPresencePaused, types.ChatPresenceMediaText)
		out = &waE2E.Message{Conversation: proto.String(msg.Text)}
	}
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err := cli.SendMessage(c, jid, out)
	return false, err
}
