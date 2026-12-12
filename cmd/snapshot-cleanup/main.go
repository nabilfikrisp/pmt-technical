package main

import (
	"os"
	"time"

	"pmt-technical/internal/config"
	"pmt-technical/internal/logger"
	"pmt-technical/internal/usagesnapshot"
)

func main() {
	log := logger.New(os.Stdout, "snapshot-cleanup")
	cfg, err := config.Load()
	if err != nil {
		log.Error("snapshot_cleanup_failed", "error", err)
		os.Exit(1)
	}
	log = log.With("directory", cfg.Snapshot.Dir)
	deleted, err := usagesnapshot.Cleanup(cfg.Snapshot.Dir, time.Now())
	if err != nil {
		log.Error("snapshot_cleanup_failed", "deleted", deleted, "error", err)
		os.Exit(1)
	}
	log.Info("snapshot_cleanup_completed", "deleted", deleted)
}
