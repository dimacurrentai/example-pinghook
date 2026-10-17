package check

import (
	"context"
	"testing"
)

func TestDNS(t *testing.T) {
	if r := Run(context.Background(), Target{Name: "lo", Kind: KindDNS, Addr: "localhost"}); !r.Up {
		t.Fatalf("localhost must resolve, got %v", r.Err)
	}
	// .invalid is reserved (RFC 2606) and never resolves.
	if r := Run(context.Background(), Target{Name: "nx", Kind: KindDNS, Addr: "pinghook.invalid"}); r.Up {
		t.Fatal("a name that does not exist must be down")
	}
}
