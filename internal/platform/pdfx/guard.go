//go:build !pdf_oxide_stub

package pdfx

// The inspector writes the cgo flags into cgo_flags.go, and that file declares
// this symbol. Without it the build stops here instead of failing at link time
// with "cannot find -lpdf_oxide", which does not say what to run.
//
// `just pdf-flags` writes the file; `go build -tags pdf_oxide_stub ./...` builds
// the stub that answers every extraction with ErrNotInstalled.
var _ = pdfOxideFlagsMissingRunJustPdfFlags
