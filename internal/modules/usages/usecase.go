package usages

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pmt-technical/internal/pagination"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Create(ctx context.Context, record Usage) (Usage, error) {
	record.SubscriberID = strings.TrimSpace(record.SubscriberID)
	if record.SubscriberID == "" {
		return Usage{}, fmt.Errorf("%w: subscriberId is required", ErrInvalidUsage)
	}
	if record.CallMinutes < 0 || record.SMSCount < 0 || record.DataUsageMB < 0 {
		return Usage{}, fmt.Errorf("%w: usage counters must be non-negative", ErrInvalidUsage)
	}

	record.Timestamp = time.Now().UTC()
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
	return u.repo.List(ctx, strings.TrimSpace(subscriberID), offset, limit)
}
