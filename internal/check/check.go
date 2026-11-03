// Package check probes targets.
package check

import (
	"context"
	"fmt"
	"time"

	"github.com/dimacurrentai/pinghook/internal/notify"
)

// DefaultTimeout applies to targets that do not set their own.
const DefaultTimeout = 5 * time.Second

// Target is one thing to probe.
type Target struct {
	Name     string
	Kind     CheckKind
	Addr     string
	Timeout  time.Duration
	Severity notify.Severity
}

// Result is the outcome of one probe.
type Result struct {
	Up      bool
	Err     error
	Latency time.Duration
}

// Run probes t once. It never returns an error: a failed probe is a Result
// with Up == false.
func Run(ctx context.Context, t Target) Result {
	timeout := t.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	var err error
	switch t.Kind {
	case KindHTTP:
		err = checkHTTP(ctx, t.Addr)
	case KindTCP:
		err = checkTCP(ctx, t.Addr)
	case KindDNS:
		err = checkDNS(ctx, t.Addr)
	default:
		err = fmt.Errorf("unsupported check kind %q", t.Kind)
	}
	return Result{Up: err == nil, Err: err, Latency: time.Since(start)}
}
