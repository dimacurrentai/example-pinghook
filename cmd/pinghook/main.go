// Command pinghook checks targets on an interval and posts a webhook when
// one of them changes state.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/dimacurrentai/pinghook/internal/check"
	"github.com/dimacurrentai/pinghook/internal/config"
	"github.com/dimacurrentai/pinghook/internal/monitor"
)

func main() {
	configPath := flag.String("config", "pinghook.json", "path to the JSON config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("pinghook: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := log.New(os.Stderr, "pinghook: ", log.LstdFlags)
	logger.Printf("watching %d targets every %s", len(cfg.Targets), cfg.Interval)

	m := &monitor.Monitor{
		Targets:  cfg.Targets,
		Interval: cfg.Interval,
		Notifier: check.NewDispatcher(cfg.Webhook),
		Log:      logger,
	}
	m.Run(ctx)
}
