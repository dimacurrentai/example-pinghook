// Package config loads and validates the JSON config file.
package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dimacurrentai/pinghook/internal/check"
)

// DefaultInterval applies when the config does not set one.
const DefaultInterval = time.Minute

type file struct {
	Interval string        `json:"interval"`
	Webhook  string        `json:"webhook"`
	Targets  []targetEntry `json:"targets"`
}

type targetEntry struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Addr    string `json:"addr"`
	Timeout string `json:"timeout"`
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
		cfg.Interval = d
	}
	for i, e := range f.Targets {
		t, err := e.target()
		if err != nil {
			return nil, fmt.Errorf("target %d (%q): %w", i+1, e.Name, err)
		}
		cfg.Targets = append(cfg.Targets, t)
	}
	return cfg, nil
}

func (e targetEntry) target() (check.Target, error) {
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
	return t, nil
}
