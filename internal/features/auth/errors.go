package auth

import "errors"

var (
	// ErrInvalidCredentials covers an unknown account and a wrong password; the
	// two must never be distinguishable to the caller.
	ErrInvalidCredentials    = errors.New("nama pengguna atau kata sandi salah")
	ErrAccountLocked         = errors.New("terlalu banyak percobaan masuk, coba lagi nanti")
	ErrAccountInactive       = errors.New("akun ini dinonaktifkan")
	ErrInvalidInput          = errors.New("nama pengguna dan kata sandi wajib diisi")
	ErrUsernameTaken         = errors.New("nama pengguna sudah dipakai")
	ErrRegistrationClosed    = errors.New("registrasi publik ditutup")
	ErrProviderUnavailable   = errors.New("penyedia login belum diaktifkan")
	ErrOAuthFailed           = errors.New("login pihak ketiga gagal")
	ErrOAuthState            = errors.New("sesi login pihak ketiga kedaluwarsa")
	ErrOAuthIdentityNotFound = errors.New("identitas login belum tertaut")
)
