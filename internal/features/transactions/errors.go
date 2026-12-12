package transactions

import "errors"

var (
	ErrNotFound                   = errors.New("transaksi tidak ditemukan")
	ErrInvalid                    = errors.New("data transaksi tidak valid")
	ErrAmountZero                 = errors.New("nominal transaksi tidak boleh nol")
	ErrSplitMismatch              = errors.New("jumlah anak split tidak sama dengan nominal induk")
	ErrSplitNeedsCategory         = errors.New("setiap anak split wajib punya pos")
	ErrSameAccount                = errors.New("pindah dana harus ke rekening berbeda")
	ErrAccountNotFound            = errors.New("rekening tidak ditemukan")
	ErrForeignAccount             = errors.New("rekening bukan milik anggaran ini")
	ErrCategoryNotFound           = errors.New("pos tidak ditemukan")
	ErrPayeeNotFound              = errors.New("penerima tidak ditemukan")
	ErrInvalidState               = errors.New("status transaksi tidak dikenal")
	ErrInvalidDate                = errors.New("tanggal transaksi tidak valid")
	ErrCategoryOnlyForCardPayment = errors.New("pos hanya boleh untuk pembayaran kartu kredit")
)
