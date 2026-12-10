package subscribers_test

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/testutil"
)

func TestSubscriberRepository(t *testing.T) {
	t.Parallel()
	config := testutil.MigratePostgres(t, os.DirFS("../../../migrations/psql"))
	pool := testutil.OpenPostgres(t, t.Context(), config)
	repository := subscribers.NewRepo(pool)

	want := subscribers.Subscriber{
		ID:             "SUB02",
		Name:           "Sari",
		Plan:           subscribers.PlanPremium,
		ActivationDate: time.Date(2022, time.May, 3, 0, 0, 0, 0, time.UTC),
	}
	subscriber, err := repository.GetByID(t.Context(), want.ID)
	subscriber.ActivationDate = subscriber.ActivationDate.UTC()
	if err != nil || subscriber != want {
		t.Fatalf("subscriber = %+v, want %+v, err = %v", subscriber, want, err)
	}
	_, err = repository.GetByID(t.Context(), "missing")
	if !errors.Is(err, subscribers.ErrSubscriberNotFound) {
		t.Fatalf("expected subscriber not found, got %v", err)
	}

	const totalSubscribers = 6
	for _, tc := range []struct {
		name          string
		offset, limit int
		wantIDs       []string
	}{
		{name: "page with offset", offset: 1, limit: 2, wantIDs: []string{"SUB02", "SUB03"}},
		{name: "past the end", offset: totalSubscribers, limit: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, total, err := repository.GetAll(t.Context(), tc.offset, tc.limit)
			if err != nil || total != totalSubscribers ||
				!slices.EqualFunc(got, tc.wantIDs, func(subscriber subscribers.Subscriber, id string) bool {
					return subscriber.ID == id
				}) {
				t.Fatalf(
					"got %v (total %d), want IDs %v (total %d), err = %v",
					got,
					total,
					tc.wantIDs,
					totalSubscribers,
					err,
				)
			}
		})
	}
}
