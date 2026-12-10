package usages_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pmt-technical/internal/modules/usages"
)

func TestUsageUseCase_Create_NormalizesAndSaves(t *testing.T) {
	repo := &usageRepoStub{}
	subscriberID := strings.Repeat("é", 16)
	input := usages.Usage{
		SubscriberID: " \uFEFF" + subscriberID + " ",
		SMSCount:     8,
		DataUsageMB:  1200,
		Timestamp:    time.Unix(0, 0),
	}
	created, err := usages.NewUseCase(repo).Create(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if created.Timestamp.IsZero() || created.Timestamp.Equal(input.Timestamp) ||
		created.Timestamp.Location() != time.UTC {
		t.Fatalf("expected a new UTC timestamp, got %v", created.Timestamp)
	}
	want := input
	want.SubscriberID = subscriberID
	want.Timestamp = created.Timestamp
	if created != want || repo.saved != want || repo.createCalls != 1 {
		t.Fatalf("created = %+v, stored = %+v, write attempts = %d", created, repo.saved, repo.createCalls)
	}
}

func TestUsageUseCase_Create_RejectsInvalidUsage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		record usages.Usage
	}{
		{"blank subscriber ID", usages.Usage{SubscriberID: " "}},
		{"BOM only subscriber ID", usages.Usage{SubscriberID: "\uFEFF"}},
		{"oversized subscriber ID", usages.Usage{SubscriberID: strings.Repeat("é", 16) + "A"}},
		{"negative call minutes", usages.Usage{SubscriberID: "SUB01", CallMinutes: -1}},
		{"negative SMS count", usages.Usage{SubscriberID: "SUB01", SMSCount: -1}},
		{"negative data usage", usages.Usage{SubscriberID: "SUB01", DataUsageMB: -1}},
		{"all counters zero", usages.Usage{SubscriberID: "SUB01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &usageRepoStub{}
			_, err := usages.NewUseCase(repo).Create(t.Context(), tc.record)
			if !errors.Is(err, usages.ErrInvalidUsage) || repo.createCalls != 0 {
				t.Fatalf("want invalid usage before storage, got err = %v and %d write attempts", err, repo.createCalls)
			}
		})
	}
}

func TestUsageUseCase_Create_PropagatesRepositoryError(t *testing.T) {
	storageErr := errors.New("storage failed")
	repo := &usageRepoStub{createErr: storageErr}
	created, err := usages.NewUseCase(repo).Create(t.Context(), usages.Usage{SubscriberID: "SUB01", CallMinutes: 1})
	if !errors.Is(err, storageErr) || created != (usages.Usage{}) {
		t.Fatalf("want a storage error and no created record, got record = %+v, err = %v", created, err)
	}
}

func TestUsageUseCase_List_ForwardsFilterAndOffset(t *testing.T) {
	want := usages.Usage{SubscriberID: "SUB01", CallMinutes: 20}
	repo := &usageRepoStub{records: []usages.Usage{want}, total: 3}
	records, total, err := usages.NewUseCase(repo).List(t.Context(), "\uFEFF SUB01 ", 2, 2)
	if err != nil || total != 3 || len(records) != 1 || records[0] != want {
		t.Fatalf("records = %v, total = %d, err = %v", records, total, err)
	}
	if repo.listFilter != "SUB01" || repo.listOffset != 2 || repo.listLimit != 2 {
		t.Fatalf("filter = %q, offset = %d, limit = %d", repo.listFilter, repo.listOffset, repo.listLimit)
	}
}

type usageRepoStub struct {
	createCalls int
	saved       usages.Usage
	createErr   error
	listFilter  string
	listOffset  int
	listLimit   int
	records     []usages.Usage
	total       int
}

func (r *usageRepoStub) Create(_ context.Context, record usages.Usage) error {
	r.createCalls++
	r.saved = record
	return r.createErr
}

func (r *usageRepoStub) List(_ context.Context, subscriberID string, offset, limit int) ([]usages.Usage, int, error) {
	r.listFilter = subscriberID
	r.listOffset = offset
	r.listLimit = limit
	return r.records, r.total, nil
}
