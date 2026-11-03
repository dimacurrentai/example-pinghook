package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Event is one state change of one target.
type Event struct {
	Target   string    `json:"target"`
	Kind     string    `json:"kind"`
	Severity Severity  `json:"severity"`
	Up       bool      `json:"up"`
	Error    string    `json:"error,omitempty"`
	At       time.Time `json:"at"`
}

type batchBody struct {
	Batch []Event `json:"batch"`
}

// BatchInterval is how often queued warn events are sent in one batch.
const BatchInterval = 10 * time.Minute

// Dispatcher delivers events to a webhook URL.
type Dispatcher struct {
	URL    string
	Client *http.Client

	mu      sync.Mutex
	pending []Event
}

// NewDispatcher returns a Dispatcher that posts to url.
func NewDispatcher(url string) *Dispatcher {
	return &Dispatcher{URL: url, Client: http.DefaultClient}
}

// Notify handles one state change according to its severity: page events are
// posted right away, warn events are queued for the next Flush, and info
// events are not sent at all (the monitor logs them).
func (d *Dispatcher) Notify(ctx context.Context, e Event) error {
	switch {
	case e.Severity.Immediate():
		return d.post(ctx, e)
	case e.Severity == SeverityWarn:
		d.mu.Lock()
		d.pending = append(d.pending, e)
		d.mu.Unlock()
	}
	return nil
}

// Flush sends every queued warn event in a single request. If the post
// fails the events stay queued for the next Flush.
func (d *Dispatcher) Flush(ctx context.Context) error {
	d.mu.Lock()
	events := d.pending
	d.pending = nil
	d.mu.Unlock()
	if len(events) == 0 {
		return nil
	}
	if err := d.post(ctx, batchBody{Batch: events}); err != nil {
		d.mu.Lock()
		d.pending = append(events, d.pending...)
		d.mu.Unlock()
		return err
	}
	return nil
}

func (d *Dispatcher) post(ctx context.Context, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.URL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}
