// Command pinghook checks targets on an interval and posts a webhook when
// one of them changes state.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dimacurrentai/pinghook/internal/config"
	"github.com/dimacurrentai/pinghook/internal/monitor"
	"github.com/dimacurrentai/pinghook/internal/notify"
)

func main() {
	configPath := flag.String("config", "pinghook.json", "path to the JSON config file")
	checkOnly := flag.Bool("check", false, "validate the config and exit")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("pinghook: %v", err)
	}

	if *checkOnly {
		fmt.Printf("ok: %d targets, interval %s\n", len(cfg.Targets), cfg.Interval)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := log.New(os.Stderr, "pinghook: ", log.LstdFlags)
	logger.Printf("watching %d targets every %s", len(cfg.Targets), cfg.Interval)

	d := notify.NewDispatcher(cfg.Webhook)
	m := &monitor.Monitor{Targets: cfg.Targets, Interval: cfg.Interval, Notifier: d, Log: logger}

	// warn events are queued by the dispatcher; send them every BatchInterval
	// and once more on the way out.
	done := make(chan struct{})
	go func() {
		defer close(done)
		flushEvery(ctx, d, notify.BatchInterval, logger)
	}()
	m.Run(ctx)
	<-done
}

func flushEvery(ctx context.Context, d *notify.Dispatcher, every time.Duration, logger *log.Logger) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			flush(d, logger)
			return
		case <-t.C:
			flush(d, logger)
		}
	}
}

func flush(d *notify.Dispatcher, logger *log.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := d.Flush(ctx); err != nil {
		logger.Printf("sending the warn batch: %v", err)
	}
}
