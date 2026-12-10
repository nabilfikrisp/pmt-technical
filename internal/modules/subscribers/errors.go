package subscribers

import (
	"errors"

	"pmt-technical/internal/pagination"
)

var ErrSubscriberNotFound = errors.New("subscriber not found")
var ErrInvalidSubscriberID = errors.New("subscriber ID must be valid UTF-8 and cannot contain NUL characters")
var ErrInvalidPagination = pagination.ErrInvalid
