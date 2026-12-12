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

	t.Run("generates subscriber IDs", func(t *testing.T) {
		wantSeed := []string{"SUB01:Amir", "SUB02:Sari", "SUB03:Budi", "SUB04:Dewi", "SUB05:Rian", "SUB06:Nia"}
		seed, _, err := repository.GetAll(t.Context(), 0, len(wantSeed))
		if err != nil || !slices.EqualFunc(seed, wantSeed, func(subscriber subscribers.Subscriber, want string) bool {
			return subscriber.ID+":"+subscriber.Name == want
		}) {
			t.Fatalf("seeded subscribers = %+v, want %v, err = %v", seed, wantSeed, err)
		}

		const insert = `
			INSERT INTO subscribers (name, plan, activation_date)
			VALUES ('Test subscriber', 'Basic', DATE '2024-01-01')
			RETURNING id`
		for _, want := range []string{"SUB07", "SUB08"} {
			var id string
			if err := pool.QueryRow(t.Context(), insert).Scan(&id); err != nil || id != want {
				t.Fatalf("generated ID = %q, want %q, err = %v", id, want, err)
			}
		}
		if _, err := pool.Exec(t.Context(), "SELECT setval('subscriber_id_seq', 99)"); err != nil {
			t.Fatal(err)
		}
		var id string
		if err := pool.QueryRow(t.Context(), insert).Scan(&id); err != nil || id != "SUB100" {
			t.Fatalf("generated ID = %q, want SUB100, err = %v", id, err)
		}
	})
}
