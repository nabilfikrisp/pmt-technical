package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pmt-technical/internal/config"
	"pmt-technical/internal/logger"
	"pmt-technical/internal/usagesnapshot"
)

func main() {
	slot := flag.String("slot", "full", "export slot: full, 08:00, 12:00, or 15:00 WIB")
	flag.Parse()
	log := logger.New(os.Stdout, "snapshot")
	if err := run(log, *slot); err != nil {
		log.Error("snapshot_failed", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, slot string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return usagesnapshot.Run(ctx, cfg, log, time.Now(), slot)
}
