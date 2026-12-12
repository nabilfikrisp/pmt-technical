package usagesnapshot

import (
	"testing"
	"time"
)

func TestSnapshotWindow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		slot, at, start, end string
	}{
		{"08:00", "2025-08-01T01:00:00Z", "2025-07-31T08:00:00Z", "2025-08-01T01:00:00Z"},
		{"12:00", "2025-08-01T05:00:01Z", "2025-08-01T01:00:00Z", "2025-08-01T05:00:00Z"},
		{"15:00", "2025-08-01T08:00:05Z", "2025-08-01T05:00:00Z", "2025-08-01T08:00:00Z"},
		{"08:00", "2025-08-01T00:59:59Z", "2025-07-30T08:00:00Z", "2025-07-31T01:00:00Z"},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		window, err := snapshotWindow(at, tc.slot)
		if err != nil {
			t.Fatal(err)
		}
		start := window.Start.UTC().Format(time.RFC3339)
		end := window.End.UTC().Format(time.RFC3339)
		if start != tc.start || end != tc.end {
			t.Errorf("slot %s at %s = [%s, %s), want [%s, %s)", tc.slot, tc.at, start, end, tc.start, tc.end)
		}
	}
}
