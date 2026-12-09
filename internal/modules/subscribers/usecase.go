package subscribers

import (
	"context"
	"math"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetByID(ctx context.Context, id string) (Subscriber, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *UseCase) GetAll(ctx context.Context, page, limit int) ([]Subscriber, int, error) {
	if page < 1 || limit < 1 || limit > 100 {
		return nil, 0, ErrInvalidPagination
	}

	offset := math.MaxInt
	if page-1 <= math.MaxInt/limit {
		offset = (page - 1) * limit
	}
	return u.repo.GetAll(ctx, offset, limit)
}
