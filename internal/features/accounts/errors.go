package accounts

import "errors"

var (
	ErrNotFound          = errors.New("rekening tidak ditemukan")
	ErrInvalid           = errors.New("data rekening tidak valid")
	ErrAccountHasBalance = errors.New("rekening masih punya saldo")
	ErrAccountInUse      = errors.New("rekening masih punya transaksi")
	ErrAlreadyReconciled = errors.New("rekening sudah direkonsiliasi untuk tanggal dan saldo itu")
)
