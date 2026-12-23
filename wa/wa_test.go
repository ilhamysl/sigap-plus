package main

import (
	"context"
	"testing"
	"time"
)

func TestNormalizeTargets(t *testing.T) {
	p, isGrp, ok := normalizeTarget("0812-3456-7890")
	if !ok || isGrp || p != "6281234567890" {
		t.Fatalf("unexpected phone normalize: %q %v %v", p, isGrp, ok)
	}
	g, isGrp, ok := normalizeTarget("120363012345678901@g.us")
	if !ok || !isGrp || g != "120363012345678901@g.us" {
		t.Fatalf("unexpected group normalize: %q %v %v", g, isGrp, ok)
	}
}

type fakeSender struct {
	sent []string
}

func (f *fakeSender) ready() bool { return true }
func (f *fakeSender) deliver(_ context.Context, to string, _ outMsg) (bool, error) {
	f.sent = append(f.sent, to)
	return false, nil
}
func (f *fakeSender) wakeup() <-chan struct{} { return make(chan struct{}) }

func TestQueueDedupAndNext(t *testing.T) {
	cfg := config{
		dataDir:   t.TempDir(),
		perHour:   10,
		perTarget: 5,
		maxAge:    time.Hour,
	}
	q := newQueue(cfg, &fakeSender{})

	r1, err := q.enqueue([]string{"081234567890"}, "Halo", "k1")
	if err != nil || r1.Queued != 1 {
		t.Fatalf("enqueue 1 failed: %+v %v", r1, err)
	}
	r2, err := q.enqueue([]string{"081234567890"}, "Halo lagi", "k1")
	if err != nil || r2.Skipped != 1 {
		t.Fatalf("expected dedup skip, got %+v %v", r2, err)
	}
}
