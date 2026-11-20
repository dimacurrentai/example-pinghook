package config

import (
	"strings"
	"testing"
	"time"

	"github.com/dimacurrentai/pinghook/internal/check"
	"github.com/dimacurrentai/pinghook/internal/notify"
)

func TestParse(t *testing.T) {
	cfg, err := Parse(strings.NewReader(`{
		"interval": "30s",
		"webhook": "https://hooks.example.com/x",
		"targets": [
			{"name": "api", "kind": "http", "addr": "https://example.com/healthz"},
			{"name": "db", "kind": "tcp", "addr": "db.internal:5432", "timeout": "2s"}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != 30*time.Second || len(cfg.Targets) != 2 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Targets[1].Kind != check.KindTCP || cfg.Targets[1].Timeout != 2*time.Second {
		t.Fatalf("unexpected second target: %+v", cfg.Targets[1])
	}
}

func parseErr(t *testing.T, doc string) error {
	t.Helper()
	_, err := Parse(strings.NewReader(doc))
	if err == nil {
		t.Fatalf("want an error for %s", doc)
	}
	return err
}

func TestParseRejectsUnknownKind(t *testing.T) {
	err := parseErr(t, `{"webhook": "x", "targets": [{"name": "a", "kind": "gopher", "addr": "a"}]}`)
	if !strings.Contains(err.Error(), "gopher") {
		t.Fatalf("the error should name the bad value: %v", err)
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	parseErr(t, `{"webhook": "x", "intervall": "1s", "targets": []}`)
}

func TestParseRequiresWebhook(t *testing.T) {
	parseErr(t, `{"targets": []}`)
}

func TestParseRejectsDuplicateNames(t *testing.T) {
	parseErr(t, `{"webhook": "x", "targets": [
		{"name": "a", "kind": "tcp", "addr": "a:1"},
		{"name": "a", "kind": "tcp", "addr": "b:1"}]}`)
}

func TestParseRejectsTinyInterval(t *testing.T) {
	parseErr(t, `{"webhook": "x", "interval": "10ms", "targets": []}`)
}

func TestExampleConfigParses(t *testing.T) {
	if _, err := Load("../../pinghook.example.json"); err != nil {
		t.Fatal(err)
	}
}

func TestSeverityDefault(t *testing.T) {
	cfg, err := Parse(strings.NewReader(`{"webhook": "x", "targets": [{"name": "a", "kind": "tcp", "addr": "a:1"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Targets[0].Severity; got != notify.SeverityWarn {
		t.Fatalf("default severity = %q", got)
	}
}

func TestSeverityIsParsed(t *testing.T) {
	cfg, err := Parse(strings.NewReader(`{"webhook": "x", "targets": [{"name": "a", "kind": "tcp", "addr": "a:1", "severity": "info"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Targets[0].Severity; got != notify.SeverityInfo {
		t.Fatalf("severity = %q", got)
	}
}

func TestParseRejectsUnknownSeverity(t *testing.T) {
	parseErr(t, `{"webhook": "x", "targets": [{"name": "a", "kind": "tcp", "addr": "a:1", "severity": "fatal"}]}`)
}

func TestParseRejectsICMP(t *testing.T) {
	// icmp was removed because it needs root; configs that still use it must
	// fail at startup, not run without the check.
	parseErr(t, `{"webhook": "x", "targets": [{"name": "gw", "kind": "icmp", "addr": "10.0.0.1"}]}`)
}

func TestParseAcceptsDNS(t *testing.T) {
	cfg, err := Parse(strings.NewReader(`{"webhook": "x", "targets": [{"name": "zone", "kind": "dns", "addr": "example.com"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Targets[0].Kind != check.KindDNS {
		t.Fatalf("kind = %q", cfg.Targets[0].Kind)
	}
}
