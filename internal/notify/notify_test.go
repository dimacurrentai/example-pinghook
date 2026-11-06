package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type recorder struct {
	mu     sync.Mutex
	bodies []map[string]any
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.bodies)
}

func newServer(t *testing.T) (*httptest.Server, *recorder) {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			t.Errorf("bad body: %v", err)
		}
		rec.mu.Lock()
		rec.bodies = append(rec.bodies, m)
		rec.mu.Unlock()
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

func event(sev Severity, up bool) Event {
	return Event{Target: "api", Kind: "http", Severity: sev, Up: up, At: time.Now()}
}

func TestPageIsSentImmediately(t *testing.T) {
	srv, rec := newServer(t)
	d := NewDispatcher(srv.URL)
	if err := d.Notify(context.Background(), event(SeverityPage, false)); err != nil {
		t.Fatal(err)
	}
	if rec.count() != 1 {
		t.Fatalf("want 1 request, got %d", rec.count())
	}

	if rec.bodies[0]["version"] != float64(PayloadVersion) {
		t.Fatalf("version = %v", rec.bodies[0]["version"])
	}
	evs, _ := rec.bodies[0]["events"].([]any)
	if len(evs) != 1 {
		t.Fatalf("want 1 event in the body, got %d", len(evs))
	}
	if got := evs[0].(map[string]any)["severity"]; got != "page" {
		t.Fatalf("severity = %v", got)
	}
}

func TestWarnIsBatched(t *testing.T) {
	srv, rec := newServer(t)
	d := NewDispatcher(srv.URL)
	ctx := context.Background()
	d.Notify(ctx, event(SeverityWarn, false))
	d.Notify(ctx, event(SeverityWarn, true))
	if rec.count() != 0 {
		t.Fatalf("warn must wait for the batch, got %d requests", rec.count())
	}
	if err := d.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if rec.count() != 1 {
		t.Fatalf("want 1 batch request, got %d", rec.count())
	}

	if rec.bodies[0]["version"] != float64(PayloadVersion) {
		t.Fatalf("version = %v", rec.bodies[0]["version"])
	}
	if evs, _ := rec.bodies[0]["events"].([]any); len(evs) != 2 {
		t.Fatalf("want 2 events in the batch, got %d", len(evs))
	}

	if err := d.Flush(ctx); err != nil || rec.count() != 1 {
		t.Fatalf("an empty flush must not post (err=%v, requests=%d)", err, rec.count())
	}
}

func TestInfoIsNeverSent(t *testing.T) {
	srv, rec := newServer(t)
	d := NewDispatcher(srv.URL)
	ctx := context.Background()
	d.Notify(ctx, event(SeverityInfo, false))
	d.Flush(ctx)
	if rec.count() != 0 {
		t.Fatalf("info must not be sent, got %d requests", rec.count())
	}
}
