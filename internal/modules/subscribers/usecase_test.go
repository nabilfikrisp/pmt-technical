package subscribers_test

import (
	"context"
	"errors"
	"math"
	"testing"

	"pmt-technical/internal/modules/subscribers"
)

func TestSubscriberUseCase_GetAll_Pagination(t *testing.T) {
	for _, tc := range []struct {
		name       string
		page       int
		limit      int
		wantOffset int
		invalid    bool
	}{
		{name: "first page", page: 1, limit: 10, wantOffset: 0},
		{name: "second page", page: 2, limit: 2, wantOffset: 2},
		{name: "offset overflow", page: math.MaxInt, limit: 2, wantOffset: math.MaxInt},
		{name: "invalid page", page: 0, limit: 10, invalid: true},
		{name: "invalid limit", page: 1, limit: 0, invalid: true},
		{name: "limit above maximum", page: 1, limit: 101, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &paginationRepo{}
			useCase := subscribers.NewUseCase(repo)
			_, _, err := useCase.GetAll(t.Context(), tc.page, tc.limit)
			if tc.invalid {
				if !errors.Is(err, subscribers.ErrInvalidPagination) || repo.called {
					t.Fatalf(
						"want invalid pagination before calling the repository; err = %v, called = %t",
						err,
						repo.called,
					)
				}
				return
			}
			if err != nil || !repo.called || repo.offset != tc.wantOffset || repo.limit != tc.limit {
				t.Fatalf("want offset %d and limit %d; got %+v, err = %v", tc.wantOffset, tc.limit, repo, err)
			}
		})
	}
}

type paginationRepo struct {
	called bool
	offset int
	limit  int
}

func (*paginationRepo) GetByID(context.Context, string) (subscribers.Subscriber, error) {
	return subscribers.Subscriber{}, subscribers.ErrSubscriberNotFound
}

func (r *paginationRepo) GetAll(_ context.Context, offset, limit int) ([]subscribers.Subscriber, int, error) {
	r.called = true
	r.offset = offset
	r.limit = limit
	return nil, 0, nil
}
