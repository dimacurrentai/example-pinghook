// Package config loads and validates the JSON config file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dimacurrentai/pinghook/internal/check"
	"github.com/dimacurrentai/pinghook/internal/notify"
)

// DefaultInterval applies when the config does not set one.
const DefaultInterval = time.Minute

// MinInterval is the shortest interval accepted. Anything below it would have
// the checks overlap their own timeouts.
const MinInterval = time.Second

// DefaultSeverity is what a target gets when it does not name one. Page is the loudest level, so an unconfigured target is never missed.
const DefaultSeverity = notify.SeverityPage

type file struct {
	Interval string        `json:"interval"`
	Webhook  string        `json:"webhook"`
	Targets  []targetEntry `json:"targets"`
}

type targetEntry struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Addr     string `json:"addr"`
	Timeout  string `json:"timeout"`
	Severity string `json:"severity"`
}

// Config is a validated config file.
type Config struct {
	Interval time.Duration
	Webhook  string
	Targets  []check.Target
}

// Load reads and validates the config at path.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Parse reads and validates a config. It is strict on purpose: unknown fields
// and unknown values (check kinds, severities) are errors, so that a typo
// stops pinghook at startup instead of quietly disabling a check.
func Parse(r io.Reader) (*Config, error) {
	var f file
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	if f.Webhook == "" {
		return nil, fmt.Errorf("webhook is required")
	}
	cfg := &Config{Interval: DefaultInterval, Webhook: f.Webhook}
	if f.Interval != "" {
		d, err := time.ParseDuration(f.Interval)
		if err != nil {
			return nil, fmt.Errorf("interval: %w", err)
		}

		if d < MinInterval {
			return nil, fmt.Errorf("interval %s is below the minimum of %s", d, MinInterval)
		}
		cfg.Interval = d
	}
	seen := map[string]bool{}
	for i, e := range f.Targets {
		t, err := e.target()
		if err != nil {
			return nil, fmt.Errorf("target %d (%q): %w", i+1, e.Name, err)
		}

		if seen[t.Name] {
			return nil, fmt.Errorf("target %d: duplicate name %q", i+1, t.Name)
		}
		seen[t.Name] = true
		cfg.Targets = append(cfg.Targets, t)
	}
	return cfg, nil
}

func (e targetEntry) target() (check.Target, error) {

	if e.Name == "" {
		return check.Target{}, errors.New("name is required")
	}
	if e.Addr == "" {
		return check.Target{}, errors.New("addr is required")
	}
	kind, err := check.ParseCheckKind(e.Kind)
	if err != nil {
		return check.Target{}, err
	}
	t := check.Target{Name: e.Name, Kind: kind, Addr: e.Addr}
	if e.Timeout != "" {
		d, err := time.ParseDuration(e.Timeout)
		if err != nil {
			return check.Target{}, fmt.Errorf("timeout: %w", err)
		}
		t.Timeout = d
	}

	sev := DefaultSeverity
	if e.Severity != "" {
		sev, err = notify.ParseSeverity(e.Severity)
		if err != nil {
			return check.Target{}, err
		}
	}
	t.Severity = sev
	return t, nil
}
