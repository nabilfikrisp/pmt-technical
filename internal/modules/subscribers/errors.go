package subscribers

import "errors"

var ErrSubscriberNotFound = errors.New("subscriber not found")
var ErrInvalidPagination = errors.New("page must be at least 1 and limit must be between 1 and 100")
