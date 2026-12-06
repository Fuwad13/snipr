package auth

import "errors"

var (
	ErrDuplicateUser      = errors.New("a user with this email or username already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrNoPasswordSet      = errors.New("user has no password set, please use a different login method")
)
