package schedules

import "errors"

var (
	ErrNotFound         = errors.New("transaksi terjadwal tidak ditemukan")
	ErrInvalid          = errors.New("data jadwal tidak valid")
	ErrAlreadyPosted    = errors.New("transaksi untuk periode ini sudah dibuat")
	ErrAccountNotFound  = errors.New("rekening tidak ditemukan")
	ErrCategoryNotFound = errors.New("pos tidak ditemukan")
	ErrPayeeNotFound    = errors.New("penerima tidak ditemukan")
)
