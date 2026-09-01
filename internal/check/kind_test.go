package check

import (
	"testing"
)

func TestParseCheckKind(t *testing.T) {
	for _, k := range CheckKinds {
		got, err := ParseCheckKind(string(k))
		if err != nil || got != k {
			t.Errorf("ParseCheckKind(%q) = %q, %v", k, got, err)
		}
	}
	if _, err := ParseCheckKind("gopher"); err == nil {
		t.Error("an unknown kind must be an error")
	}
}
