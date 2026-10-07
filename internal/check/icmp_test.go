package check

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestICMPAsRoot(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("icmp needs root")
	}
	if r := Run(context.Background(), Target{Name: "lo", Kind: KindICMP, Addr: "127.0.0.1"}); !r.Up {
		t.Fatalf("want up, got %v", r.Err)
	}
}

func TestICMPWithoutPrivilegesSaysSo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	r := Run(context.Background(), Target{Name: "lo", Kind: KindICMP, Addr: "127.0.0.1"})
	if r.Up || r.Err == nil || !strings.Contains(r.Err.Error(), "root") {
		t.Fatalf("want a down result that mentions root, got up=%v err=%v", r.Up, r.Err)
	}
}
