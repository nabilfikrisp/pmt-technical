package usages_test

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/modules/usages"
	"pmt-technical/internal/testutil"
)

func TestUsageRepository(t *testing.T) {
	t.Parallel()
	config := testutil.MigratePostgres(t, os.DirFS("../../../migrations/psql"))
	pool := testutil.OpenPostgres(t, t.Context(), config)
	repository := usages.NewRepo(pool)

	for _, tc := range []struct {
		name, subscriberID   string
		offset, limit, total int
		wantMinutes          []int
	}{
		{name: "page with offset", offset: 1, limit: 2, total: 8, wantMinutes: []int{35, 90}},
		{name: "filtered page", subscriberID: "SUB01", offset: 1, limit: 1, total: 2, wantMinutes: []int{35}},
		{name: "past the end of a filtered list", subscriberID: "SUB01", offset: 2, limit: 1, total: 2},
		{name: "no matching subscriber", subscriberID: "missing", limit: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, total, err := repository.List(t.Context(), tc.subscriberID, tc.offset, tc.limit)
			if err != nil || total != tc.total ||
				!slices.EqualFunc(got, tc.wantMinutes, func(usage usages.Usage, minutes int) bool {
					return usage.CallMinutes == minutes
				}) {
				t.Fatalf(
					"got %v (total %d), want minutes %v (total %d), err = %v",
					got,
					total,
					tc.wantMinutes,
					tc.total,
					err,
				)
			}
		})
	}

	created := usages.Usage{
		SubscriberID: "USAGE-TEST",
		CallMinutes:  21,
		SMSCount:     8,
		DataUsageMB:  1200,
		Timestamp:    time.Date(2025, time.August, 1, 15, 0, 0, 123456000, time.UTC),
	}
	if err := repository.Create(t.Context(), created); !errors.Is(err, subscribers.ErrSubscriberNotFound) {
		t.Fatalf("create without a subscriber: got %v, want ErrSubscriberNotFound", err)
	}
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO subscribers (id, name, plan, activation_date)
		VALUES ($1, 'Usage Test', 'Basic', '2025-01-01')`, created.SubscriberID); err != nil {
		t.Fatal(err)
	}
	if err := repository.Create(t.Context(), created); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(t.Context(), "DELETE FROM subscribers WHERE id = $1", created.SubscriberID)
	if postgresErr, ok := errors.AsType[*pgconn.PgError](err); !ok ||
		postgresErr.ConstraintName != "usages_subscriber_id_fkey" {
		t.Fatalf("delete subscriber with usage: got %v, want a foreign key violation", err)
	}
	verifyStoredUsage(t, repository, created)
	pool.Close()

	reopened := usages.NewRepo(testutil.OpenPostgres(t, t.Context(), config))
	verifyStoredUsage(t, reopened, created)
}

func verifyStoredUsage(t *testing.T, repository usages.Repository, want usages.Usage) {
	t.Helper()
	items, total, err := repository.List(t.Context(), want.SubscriberID, 0, 10)
	if err != nil || total != 1 || !slices.EqualFunc(items, []usages.Usage{want}, sameUsage) {
		t.Fatalf("stored usage = %v (total %d), want [%+v] (total 1), err = %v", items, total, want, err)
	}
}

func sameUsage(a, b usages.Usage) bool {
	a.Timestamp = a.Timestamp.UTC()
	b.Timestamp = b.Timestamp.UTC()
	return a == b
}
