package monitor

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dimacurrentai/pinghook/internal/check"
	"github.com/dimacurrentai/pinghook/internal/notify"
)

type fake struct {
	mu     sync.Mutex
	events []notify.Event
}

func (f *fake) Notify(_ context.Context, e notify.Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
	return nil
}

func (f *fake) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

func newMonitor(addr string, n notify.Severity, f *fake) *Monitor {
	return &Monitor{
		Targets:  []check.Target{{Name: "api", Kind: check.KindHTTP, Addr: addr, Severity: n}},
		Interval: time.Second,
		Notifier: f,
		Log:      log.New(io.Discard, "", 0),
	}
}

func TestNotifiesOnlyOnStateChange(t *testing.T) {
	var down atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()

	f := &fake{}
	m := newMonitor(srv.URL, notify.SeverityPage, f)
	ctx := context.Background()

	m.Once(ctx)
	if f.count() != 0 {
		t.Fatalf("a healthy target at startup is not news, got %d events", f.count())
	}
	down.Store(true)
	m.Once(ctx)
	if f.count() != 1 || f.events[0].Up {
		t.Fatalf("want one down event, got %+v", f.events)
	}
	m.Once(ctx)
	if f.count() != 1 {
		t.Fatalf("still down must not repeat, got %d events", f.count())
	}
	down.Store(false)
	m.Once(ctx)
	if f.count() != 2 || !f.events[1].Up {
		t.Fatalf("want a recovery event, got %+v", f.events)
	}
}

func TestTargetDownAtStartupIsReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer srv.Close()

	f := &fake{}
	newMonitor(srv.URL, notify.SeverityWarn, f).Once(context.Background())
	if f.count() != 1 || f.events[0].Severity != notify.SeverityWarn {
		t.Fatalf("want one warn event, got %+v", f.events)
	}
}
