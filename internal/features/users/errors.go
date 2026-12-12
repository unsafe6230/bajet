package users

import "errors"

var (
	ErrNotFound       = errors.New("pengguna tidak ditemukan")
	ErrUsernameTaken  = errors.New("nama pengguna sudah dipakai")
	ErrInvalidInput   = errors.New("data pengguna tidak valid")
	ErrInvalidLocale  = errors.New("bahasa tidak dikenal")
	ErrLastAdmin      = errors.New("tidak boleh menonaktifkan admin terakhir")
	ErrPasswordReused = errors.New("kata sandi baru harus berbeda")
)
