package usagesnapshot

import (
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestExportRetries(t *testing.T) {
	t.Parallel()
	exportErr := errors.New("snapshot storage unavailable")
	for _, tc := range []struct {
		name     string
		failures int
		delays   []time.Duration
		wantErr  error
	}{
		{name: "recovers after the first failure", failures: 1, delays: []time.Duration{0, time.Second}},
		{
			name:     "returns the error after three failed attempts",
			failures: 3,
			delays:   []time.Duration{0, time.Second, 3 * time.Second},
			wantErr:  exportErr,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var delays []time.Duration
				started := time.Now()
				err := retry(t.Context(), slog.New(slog.DiscardHandler), func() error {
					delays = append(delays, time.Since(started))
					if len(delays) <= tc.failures {
						return exportErr
					}
					return nil
				})
				if !errors.Is(err, tc.wantErr) || !slices.Equal(delays, tc.delays) {
					t.Fatalf("attempt offsets = %v, err = %v, want %v and %v", delays, err, tc.delays, tc.wantErr)
				}
			})
		})
	}
}
