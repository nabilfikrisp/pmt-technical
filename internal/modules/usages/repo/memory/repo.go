package memory

import (
	"context"
	"slices"
	"sync"

	"pmt-technical/internal/modules/usages"
)

type Repository struct {
	mu      sync.RWMutex
	records []usages.Usage
}

func NewRepo(initial []usages.Usage) *Repository {
	return &Repository{records: slices.Clone(initial)}
}

func (r *Repository) Create(_ context.Context, record usages.Usage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, record)
	return nil
}

func (r *Repository) List(_ context.Context, subscriberID string) ([]usages.Usage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if subscriberID == "" {
		return slices.Clone(r.records), nil
	}

	var records []usages.Usage
	for _, record := range r.records {
		if record.SubscriberID == subscriberID {
			records = append(records, record)
		}
	}
	return records, nil
}
