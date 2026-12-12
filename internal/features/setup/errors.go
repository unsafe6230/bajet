package setup

import "errors"

var (
	ErrAlreadyInitialized = errors.New("instalasi ini sudah punya pengguna")
	ErrInvalid            = errors.New("data penyiapan tidak valid")
)
