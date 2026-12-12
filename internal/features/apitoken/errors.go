package apitoken

import "errors"

var (
	ErrNotFound       = errors.New("device token not found")
	ErrInvalidName    = errors.New("device token name is required")
	ErrInvalidClient  = errors.New("device token platform is not supported")
	ErrInvalidScope   = errors.New("device token scope is not supported")
	ErrTokenMalformed = errors.New("device token is malformed")
	ErrTokenRevoked   = errors.New("device token is revoked")
)
