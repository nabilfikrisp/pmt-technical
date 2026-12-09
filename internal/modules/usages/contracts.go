package usages

import "context"

type Repository interface {
	Create(ctx context.Context, record Usage) error
	List(ctx context.Context, subscriberID string, offset, limit int) ([]Usage, int, error)
}
