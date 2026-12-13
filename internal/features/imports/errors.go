package imports

import "errors"

var (
	ErrNotFound          = errors.New("impor tidak ditemukan")
	ErrAttachmentGone    = errors.New("lampiran tidak ditemukan")
	ErrFileGone          = errors.New("berkas lampiran sudah tidak ada")
	ErrFileTooLarge      = errors.New("berkas melebihi batas unggah")
	ErrUnsupportedType   = errors.New("hanya berkas PDF yang didukung")
	ErrInvalid           = errors.New("data impor tidak valid")
	ErrAccountNotFound   = errors.New("rekening tidak ditemukan")
	ErrCategoryNotFound  = errors.New("pos tidak ditemukan")
	ErrAlreadyCommitted  = errors.New("impor sudah diselesaikan")
	ErrNotReady          = errors.New("impor belum bisa diselesaikan")
	ErrInvalidRowStatus  = errors.New("status baris tidak dikenal")
	ErrPasswordRequired  = errors.New("berkas PDF memerlukan kata sandi")
	ErrPasswordIncorrect = errors.New("kata sandi berkas PDF salah")
)
