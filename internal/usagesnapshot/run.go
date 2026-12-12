package usagesnapshot

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"time"

	"pmt-technical/internal/config"
	"pmt-technical/internal/db"
	"pmt-technical/internal/modules/usages"
)

func Run(ctx context.Context, cfg config.Config, log *slog.Logger, at time.Time, slot string) error {
	window, err := snapshotWindow(at, slot)
	if err != nil {
		return err
	}
	if cfg.Snapshot.Dir == "" {
		return errors.New("snapshot directory is empty")
	}
	path := snapshotPath(cfg.Snapshot.Dir, at, window)
	log = log.With("snapshot_at", at.In(wib))
	if window != nil {
		log = log.With("window_start", window.Start, "window_end", window.End)
	}
	return retry(ctx, log, func() error {
		pool, err := db.Open(ctx, db.Config{
			URL:              cfg.PG.URL,
			ConnectTimeout:   cfg.PG.ConnectTimeout,
			StatementTimeout: cfg.PG.StatementTimeout,
		})
		if err != nil {
			return err
		}
		defer pool.Close()

		repo := usages.NewRepo(pool)
		rows, err := export(ctx, repo, path, window)
		if err != nil {
			return err
		}
		log.Info("snapshot_saved", "path", path, "rows", rows)
		return nil
	})
}

func snapshotPath(dir string, at time.Time, window *usages.SnapshotWindow) string {
	if window != nil {
		return filepath.Join(dir, window.End.In(wib).Format(windowFilenameLayout))
	}
	return filepath.Join(dir, at.In(wib).Format(filenameLayout))
}
