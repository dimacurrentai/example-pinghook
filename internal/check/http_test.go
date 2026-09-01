package check

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTP(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ok.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusServiceUnavailable)
	}))
	defer bad.Close()

	if r := Run(context.Background(), Target{Name: "ok", Kind: KindHTTP, Addr: ok.URL}); !r.Up {
		t.Fatalf("want up, got %v", r.Err)
	}
	if r := Run(context.Background(), Target{Name: "bad", Kind: KindHTTP, Addr: bad.URL}); r.Up {
		t.Fatal("a 503 must be down")
	}
}
