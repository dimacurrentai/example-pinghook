package check

import (
	"context"
	"os"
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
