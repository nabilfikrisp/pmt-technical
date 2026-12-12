package usagesnapshot

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

func retry(ctx context.Context, log *slog.Logger, run func() error) error {
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := run()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == maxAttempts {
			return fmt.Errorf("export failed after %d attempts: %w", attempt, err)
		}
		log.Warn("snapshot_retry", "attempt", attempt, "error", err)
		if !waitForRetry(ctx, time.Duration(attempt)*retryBaseDelay) {
			return ctx.Err()
		}
	}
}

func waitForRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return ctx.Err() == nil
	case <-ctx.Done():
		return false
	}
}
