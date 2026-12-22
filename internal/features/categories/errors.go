package categories

import "errors"

var (
	ErrNotFound      = errors.New("pos tidak ditemukan")
	ErrInvalid       = errors.New("data pos tidak valid")
	ErrGroupInUse    = errors.New("kelompok masih punya pos")
	ErrCategoryInUse = errors.New("pos masih dipakai transaksi")
	ErrLocked        = errors.New("urutan pos ini dikunci")
)
