package subscribers

import (
	"context"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (Subscriber, error)
	GetAll(ctx context.Context, offset, limit int) ([]Subscriber, int, error)
}
