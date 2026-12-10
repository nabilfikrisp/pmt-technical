package subscribers

import (
	"context"

	"pmt-technical/internal/pagination"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetByID(ctx context.Context, id string) (Subscriber, error) {
	if err := ValidateIDEncoding(id); err != nil {
		return Subscriber{}, err
	}
	return u.repo.GetByID(ctx, id)
}

func (u *UseCase) GetAll(ctx context.Context, page, limit int) ([]Subscriber, int, error) {
	offset, err := pagination.Offset(page, limit)
	if err != nil {
		return nil, 0, err
	}
	return u.repo.GetAll(ctx, offset, limit)
}
