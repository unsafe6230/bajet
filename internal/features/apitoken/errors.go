package apitoken

import "errors"

var (
	ErrNotFound       = errors.New("device token not found")
	ErrInvalidName    = errors.New("device token name is required")
	ErrInvalidClient  = errors.New("device token platform is not supported")
	ErrInvalidScope   = errors.New("device token scope is not supported")
	ErrTokenMalformed = errors.New("device token is malformed")
	ErrTokenRevoked   = errors.New("device token is revoked")
	ErrAlreadyRevoked = errors.New("device token is already revoked")
	ErrInvalidCode    = errors.New("invalid pairing code")
	ErrPairingExpired = errors.New("pairing code has expired")
	ErrPairingLocked  = errors.New("too many pairing attempts")
	ErrBudgetRequired = errors.New("a budget is required to pair a device")
)
