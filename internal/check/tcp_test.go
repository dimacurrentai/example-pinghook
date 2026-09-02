package check

import (
	"context"
	"net"
	"testing"
)

func TestTCP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if r := Run(context.Background(), Target{Name: "x", Kind: KindTCP, Addr: addr}); !r.Up {
		t.Fatalf("want up, got %v", r.Err)
	}
	ln.Close()
	if r := Run(context.Background(), Target{Name: "x", Kind: KindTCP, Addr: addr}); r.Up {
		t.Fatal("a closed port must be down")
	}
}
