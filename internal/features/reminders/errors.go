package reminders

import "errors"

var (
	ErrNotFound         = errors.New("pengingat tidak ditemukan")
	ErrInvalid          = errors.New("data pengingat tidak valid")
	ErrCategoryNotFound = errors.New("pos tidak ditemukan")
	ErrAlreadyDone      = errors.New("pengingat sudah selesai")
)
