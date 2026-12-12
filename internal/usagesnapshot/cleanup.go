package usagesnapshot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func Cleanup(dir string, now time.Time) (int, error) {
	if dir == "" {
		return 0, errors.New("snapshot directory is empty")
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read snapshot directory: %w", err)
	}

	cutoff := now.Add(-retention)
	deleted := 0
	var failures []error
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !snapshotExpired(entry.Name(), cutoff) {
			continue
		}

		err := os.Remove(filepath.Join(dir, entry.Name()))
		switch {
		case err == nil:
			deleted++
		case errors.Is(err, os.ErrNotExist):
		default:
			failures = append(failures, fmt.Errorf("remove snapshot %q: %w", entry.Name(), err))
		}
	}
	return deleted, errors.Join(failures...)
}

func snapshotExpired(name string, cutoff time.Time) bool {
	for _, layout := range []string{filenameLayout, windowFilenameLayout} {
		at, err := time.ParseInLocation(layout, name, wib)
		if err == nil && at.Format(layout) == name {
			return at.Before(cutoff)
		}
	}
	return false
}
