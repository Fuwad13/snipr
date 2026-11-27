package clicks

import "errors"

var (
	ErrLinkNotFound     = errors.New("link not found")
	ErrInvalidTimeRange = errors.New("from must be before to")
	ErrInvalidBucket    = errors.New("bucket must be one of: hour, day, week, month")
)
