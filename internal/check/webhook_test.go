package check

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
	return Event{Target: "api", Kind: KindHTTP, Severity: sev, Up: up, At: time.Now()}
}

func TestNotifyPostsTheEvent(t *testing.T) {
	srv, rec := newServer(t)
	d := NewDispatcher(srv.URL)
	if err := d.Notify(context.Background(), event(SeverityPage, false)); err != nil {
		t.Fatal(err)
	}
	if rec.count() != 1 {
		t.Fatalf("want 1 request, got %d", rec.count())
	}
	if got := rec.bodies[0]["target"]; got != "api" {
		t.Fatalf("target = %v", got)
	}
}
