package usagesnapshot

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestCleanupExpiredSnapshots(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	now := time.Date(2026, time.December, 12, 16, 0, 0, 0, wib)
	wantKept := []string{
		".usage-in-progress.tmp",
		"notes.csv",
		"usage_2026-11-12_160000_WIB.csv",
		"usage_2026-11-12_160001_WIB.csv",
		"usage_2026-11-31_080000_WIB.csv",
		"usage_window_2026-11-12_160000_WIB.csv",
		"usage_window_2026-11-13_080000_WIB.csv",
	}
	wantDeleted := []string{
		"usage_2026-11-12_155959_WIB.csv",
		"usage_window_2026-11-12_150000_WIB.csv",
	}
	for _, name := range slices.Concat(wantKept, wantDeleted) {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	subdir := "usage_2026-10-01_080000_WIB.csv"
	if err := os.Mkdir(filepath.Join(dir, subdir), 0o700); err != nil {
		t.Fatal(err)
	}
	wantKept = append(wantKept, subdir)
	slices.Sort(wantKept)

	deleted, err := Cleanup(dir, now)
	if err != nil || deleted != len(wantDeleted) {
		t.Fatalf("Cleanup deleted %d snapshots with error %v, want %d and nil", deleted, err, len(wantDeleted))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	kept := make([]string, 0, len(entries))
	for _, entry := range entries {
		kept = append(kept, entry.Name())
	}
	if !slices.Equal(kept, wantKept) {
		t.Fatalf("remaining entries = %v, want %v", kept, wantKept)
	}
}
