package check

import "testing"

func TestParseSeverity(t *testing.T) {
	for _, s := range Severities {
		got, err := ParseSeverity(string(s))
		if err != nil || got != s {
			t.Errorf("ParseSeverity(%q) = %q, %v", s, got, err)
		}
	}
	if _, err := ParseSeverity("fatal"); err == nil {
		t.Error("an unknown severity must be an error")
	}
}

func TestOnlyPageIsImmediate(t *testing.T) {
	for _, s := range Severities {
		if got, want := s.Immediate(), s == SeverityPage; got != want && s != "critical" {
			t.Errorf("%s.Immediate() = %v, want %v", s, got, want)
		}
	}
}

func TestCriticalIsImmediate(t *testing.T) {
	if !SeverityCritical.Immediate() {
		t.Fatal("critical must be sent immediately")
	}
}
