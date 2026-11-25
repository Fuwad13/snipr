package links

import "errors"

var (
	ErrLinkNotFound           = errors.New("link not found")
	ErrShortCodeAlreadyExists = errors.New("short code already exists")
	ErrInvalidURL             = errors.New("url must use http or https scheme")
	ErrInvalidShortCode       = errors.New("short code may only contain letters, numbers, hyphens, and underscores")
	ErrReservedShortCode      = errors.New("this short code is reserved")
	ErrNoUpdateFields         = errors.New("at least one field must be provided for update")
)
