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

func (r *Repository) List(_ context.Context, subscriberID string, offset, limit int) ([]usages.Usage, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if subscriberID == "" {
		total := len(r.records)
		start := min(offset, total)
		end := start + min(limit, total-start)
		return slices.Clone(r.records[start:end]), total, nil
	}

	var records []usages.Usage
	total := 0
	for _, record := range r.records {
		if record.SubscriberID != subscriberID {
			continue
		}
		if total >= offset && len(records) < limit {
			records = append(records, record)
		}
		total++
	}
	return records, total, nil
}
