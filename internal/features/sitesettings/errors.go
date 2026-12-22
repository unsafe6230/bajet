package sitesettings

import "errors"

var (
	ErrInvalid         = errors.New("pengaturan situs tidak valid")
	ErrUnknownProvider = errors.New("penyedia login tidak dikenal")
)
