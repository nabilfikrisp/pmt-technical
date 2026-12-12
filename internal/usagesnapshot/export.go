package usagesnapshot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pmt-technical/internal/modules/usages"
)

func export(
	ctx context.Context,
	repo *usages.PostgresRepository,
	path string,
	window *usages.SnapshotWindow,
) (int, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, snapshotDirMode); err != nil {
		return 0, fmt.Errorf("create snapshot directory: %w", err)
	}
	file, err := os.CreateTemp(dir, temporaryFilePattern)
	if err != nil {
		return 0, fmt.Errorf("create temporary snapshot: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()

	count, writeErr := repo.CopySnapshotCSV(ctx, file, window)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return 0, fmt.Errorf("write snapshot CSV: %w", err)
	}

	if err := os.Rename(file.Name(), path); err != nil {
		return 0, fmt.Errorf("publish snapshot: %w", err)
	}
	return count, nil
}
