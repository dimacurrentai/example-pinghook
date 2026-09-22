package check

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Event is one state change of one target.
type Event struct {
	Target   string    `json:"target"`
	Kind     CheckKind `json:"kind"`
	Severity Severity  `json:"severity"`
	Up       bool      `json:"up"`
	Error    string    `json:"error,omitempty"`
	At       time.Time `json:"at"`
}

// Dispatcher delivers events to a webhook URL.
type Dispatcher struct {
	URL    string
	Client *http.Client
}

// NewDispatcher returns a Dispatcher that posts to url.
func NewDispatcher(url string) *Dispatcher {
	return &Dispatcher{URL: url, Client: http.DefaultClient}
}

// Notify posts one state change to the webhook.
func (d *Dispatcher) Notify(ctx context.Context, e Event) error {
	return d.post(ctx, e)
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
