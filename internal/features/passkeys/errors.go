package passkeys

import "errors"

var (
	ErrNotFound   = errors.New("passkey tidak ditemukan")
	ErrInvalid    = errors.New("passkey tidak valid")
	ErrConflict   = errors.New("passkey sudah terdaftar")
	ErrUserAbsent = errors.New("pengguna tidak ditemukan")
	ErrCeremony   = errors.New("sesi passkey kedaluwarsa, mulai lagi")
)
