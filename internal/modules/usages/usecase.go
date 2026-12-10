package usages

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/pagination"
)

const maxSubscriberIDBytes = 32

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Create(ctx context.Context, record Usage) (Usage, error) {
	record.SubscriberID = normalizeSubscriberID(record.SubscriberID)
	if record.SubscriberID == "" {
		return Usage{}, fmt.Errorf("%w: subscriberId is required", ErrInvalidUsage)
	}
	if err := subscribers.ValidateIDEncoding(record.SubscriberID); err != nil {
		return Usage{}, fmt.Errorf("%w: %w", ErrInvalidUsage, err)
	}
	if len(record.SubscriberID) > maxSubscriberIDBytes {
		return Usage{}, fmt.Errorf("%w: subscriberId must be at most %d bytes", ErrInvalidUsage, maxSubscriberIDBytes)
	}
	if record.CallMinutes < 0 || record.SMSCount < 0 || record.DataUsageMB < 0 {
		return Usage{}, fmt.Errorf("%w: usage counters must be non-negative", ErrInvalidUsage)
	}
	if record.CallMinutes == 0 && record.SMSCount == 0 && record.DataUsageMB == 0 {
		return Usage{}, fmt.Errorf("%w: at least one usage counter must be greater than zero", ErrInvalidUsage)
	}

	record.Timestamp = time.Now().UTC().Truncate(time.Microsecond)
	if err := u.repo.Create(ctx, record); err != nil {
		return Usage{}, err
	}
	return record, nil
}

func (u *UseCase) List(ctx context.Context, subscriberID string, page, limit int) ([]Usage, int, error) {
	offset, err := pagination.Offset(page, limit)
	if err != nil {
		return nil, 0, err
	}
	subscriberID = normalizeSubscriberID(subscriberID)
	if err := subscribers.ValidateIDEncoding(subscriberID); err != nil {
		return nil, 0, err
	}
	return u.repo.List(ctx, subscriberID, offset, limit)
}

func normalizeSubscriberID(id string) string {
	id = strings.TrimLeftFunc(id, func(r rune) bool {
		return r == '\uFEFF' || unicode.IsSpace(r)
	})
	return strings.TrimRightFunc(id, unicode.IsSpace)
}
