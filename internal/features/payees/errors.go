package payees

import "errors"

var (
	ErrNotFound   = errors.New("penerima tidak ditemukan")
	ErrInvalid    = errors.New("data penerima tidak valid")
	ErrNameExists = errors.New("penerima dengan nama itu sudah ada")
	ErrCategory   = errors.New("pos tidak ditemukan")
)
