package auth

import "errors"

var (
	// ErrInvalidCredentials covers an unknown account and a wrong password; the
	// two must never be distinguishable to the caller.
	ErrInvalidCredentials = errors.New("nama pengguna atau kata sandi salah")
	ErrAccountLocked      = errors.New("terlalu banyak percobaan masuk, coba lagi nanti")
	ErrAccountInactive    = errors.New("akun ini dinonaktifkan")
	ErrInvalidInput       = errors.New("nama pengguna dan kata sandi wajib diisi")
)
