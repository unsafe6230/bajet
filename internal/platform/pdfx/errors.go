package pdfx

import "errors"

// Errors returned by Extract. They live outside the build-tagged files so the
// stub build answers with the same classifications as the real one.
var (
	// ErrPasswordRequired means the document is encrypted and no usable
	// password was supplied.
	ErrPasswordRequired = errors.New("pdfx: password required")
	// ErrPasswordIncorrect means a password was supplied but rejected.
	ErrPasswordIncorrect = errors.New("pdfx: incorrect password")
	// ErrNotInstalled is the failure a stub build returns. The real build never
	// produces it; the message names the recipe either way so a caller can print it.
	ErrNotInstalled = errors.New(
		"pdfx: pustaka pdf_oxide belum dipasang; jalankan `just pdf-flags`",
	)
)
