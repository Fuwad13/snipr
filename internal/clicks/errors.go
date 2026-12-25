package clicks

import "errors"

var (
	ErrLinkNotFound     = errors.New("link not found")
	ErrInvalidTimeRange = errors.New("from must be before to")
	ErrInvalidBucket    = errors.New("bucket must be one of: hour, day, week, month")
	ErrInvalidSplit     = errors.New("split must be one of: source, country, device, browser, os, link, kind")
	ErrInvalidTimeZone  = errors.New("tz must be an IANA time zone, for example Asia/Dhaka")
	ErrTooManyBuckets   = errors.New("too many buckets for this range; use a larger bucket")
)
