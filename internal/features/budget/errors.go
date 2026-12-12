package budget

import "errors"

var (
	// ErrNotFound is returned for an absent budget and for one the caller is not
	// a member of; the two cases must be indistinguishable.
	ErrNotFound    = errors.New("anggaran tidak ditemukan")
	ErrInvalid     = errors.New("data anggaran tidak valid")
	ErrForbidden   = errors.New("hanya pemilik anggaran yang boleh mengubah anggota")
	ErrLastOwner   = errors.New("anggaran harus punya minimal satu pemilik")
	ErrMemberTaken = errors.New("pengguna bukan anggota anggaran ini")
)
