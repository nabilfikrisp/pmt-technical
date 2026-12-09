package memory

import (
	"context"
	"slices"
	"strings"

	"pmt-technical/internal/modules/subscribers"
)

type Repository struct {
	byID map[string]subscribers.Subscriber
}

func NewRepo(initial []subscribers.Subscriber) *Repository {
	byID := make(map[string]subscribers.Subscriber, len(initial))
	for _, subscriber := range initial {
		byID[subscriber.ID] = subscriber
	}
	return &Repository{byID: byID}
}

func (r *Repository) GetByID(_ context.Context, id string) (subscribers.Subscriber, error) {
	subscriber, ok := r.byID[id]
	if !ok {
		return subscribers.Subscriber{}, subscribers.ErrSubscriberNotFound
	}

	return subscriber, nil
}

func (r *Repository) GetAll(_ context.Context, offset, limit int) ([]subscribers.Subscriber, int, error) {
	total := len(r.byID)
	if offset >= total {
		return []subscribers.Subscriber{}, total, nil
	}

	records := make([]subscribers.Subscriber, 0, total)
	for _, subscriber := range r.byID {
		records = append(records, subscriber)
	}
	slices.SortFunc(records, func(a, b subscribers.Subscriber) int {
		return strings.Compare(a.ID, b.ID)
	})

	end := offset + min(limit, total-offset)
	return records[offset:end], total, nil
}
