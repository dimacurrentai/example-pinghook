// Package monitor runs checks on an interval and reports state changes.
package monitor

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/dimacurrentai/pinghook/internal/check"
	"github.com/dimacurrentai/pinghook/internal/notify"
)

// Notifier receives state changes.
type Notifier interface {
	Notify(ctx context.Context, e notify.Event) error
}

// Monitor probes Targets every Interval and tells Notifier when one of them
// goes down or comes back up.
type Monitor struct {
	Targets  []check.Target
	Interval time.Duration
	Notifier Notifier
	Log      *log.Logger

	state map[string]bool // last known state by target name; true is up
}

// Run checks until ctx is done.
func (m *Monitor) Run(ctx context.Context) {
	m.Once(ctx)
	t := time.NewTicker(m.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.Once(ctx)
		}
	}
}

// Once runs one round of checks. Targets are probed concurrently, so a slow
// target cannot hold up the others, and their results are recorded in order.
func (m *Monitor) Once(ctx context.Context) {
	if m.state == nil {
		m.state = map[string]bool{}
	}
	results := make([]check.Result, len(m.Targets))
	var wg sync.WaitGroup
	for i, t := range m.Targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = check.Run(ctx, t)
		}()
	}
	wg.Wait()
	for i, t := range m.Targets {
		m.record(ctx, t, results[i])
	}
}

func (m *Monitor) record(ctx context.Context, t check.Target, r check.Result) {
	prev, seen := m.state[t.Name]
	m.state[t.Name] = r.Up
	if r.Up && !seen {
		return // the first sighting of a healthy target is not news
	}
	if seen && prev == r.Up {
		return
	}
	e := notify.Event{
		Target:   t.Name,
		Kind:     string(t.Kind),
		Severity: t.Severity,
		Up:       r.Up,
		At:       time.Now().UTC(),
	}
	if r.Err != nil {
		e.Error = r.Err.Error()
	}
	if r.Up {
		m.logf("%s (%s) is up", t.Name, t.Addr)
	} else {
		m.logf("%s (%s) is down: %v", t.Name, t.Addr, r.Err)
	}
	if err := m.Notifier.Notify(ctx, e); err != nil {
		m.logf("notifying about %s: %v", t.Name, err)
	}
}

func (m *Monitor) logf(format string, args ...any) {
	if m.Log != nil {
		m.Log.Printf(format, args...)
	}
}
