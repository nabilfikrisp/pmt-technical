package subscribers

import (
	"errors"

	"pmt-technical/internal/pagination"
)

var ErrSubscriberNotFound = errors.New("subscriber not found")
var ErrInvalidPagination = pagination.ErrInvalid
