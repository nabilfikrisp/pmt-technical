package pagination

import (
	"errors"
	"math"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	maxLimit     = 100
)

var ErrInvalid = errors.New("page must be at least 1 and limit must be between 1 and 100")

// Offset translates a one-based page into a record offset.
func Offset(page, limit int) (int, error) {
	if page < 1 || limit < 1 || limit > maxLimit {
		return 0, ErrInvalid
	}
	// An offset that would overflow is already past the end of any result set.
	if page-1 > math.MaxInt/limit {
		return math.MaxInt, nil
	}
	return (page - 1) * limit, nil
}
