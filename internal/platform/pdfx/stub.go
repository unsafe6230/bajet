//go:build pdf_oxide_stub

// Package pdfx turns a PDF into rows of words with coordinates. Without the
// installer's cgo flags there is no native library to link, so this file keeps
// the package compiling and turns every extraction into the same clear failure.
package pdfx

import "bajet/internal/platform/pdfdoc"

// Word is a single word together with its position.
type Word struct {
	Text     string
	X0       float64
	X1       float64
	Top      float64
	Bottom   float64
	FontName string
	FontSize float64
	Sequence int64
}

// Row is a set of words grouped onto the same visual line.
type Row struct {
	Content string
	Words   []Word
}

// Page is one page of a document, numbered from 1.
type Page struct {
	PageNumber int
	Rows       []Row
}

// Result is the extracted document. It is empty here because nothing can be
// extracted without the native library.
type Result struct {
	Pages      []Page
	TotalPages int
	Version    string
	Encrypted  bool
	Fonts      []Font
	Info       Info
}

// Info is the subset of the document information dictionary the reader exposes.
type Info struct {
	Title        string
	Author       string
	Producer     string
	CreationDate string
}

// Font is one font used by a page.
type Font struct {
	Name       string
	Type       string
	Encoding   string
	IsEmbedded bool
}

// Extraction carries the extraction outcome.
type Extraction struct {
	Result        *Result
	UnmappedFonts []string
}

// Extract reads a path. It never touches the filesystem here: without the
// native library there is nothing to read.
func Extract(string, string, float64) (*Extraction, error) {
	return nil, ErrNotInstalled
}

// ExtractBytes reads a document held in memory.
func ExtractBytes([]byte, string, float64) (*Extraction, error) {
	return nil, ErrNotInstalled
}

// CheckPassword cannot authenticate without the native reader.
func CheckPassword([]byte, string) error { return ErrNotInstalled }

// FirstPageText returns nothing, because extraction failed.
func FirstPageText(*Result) string { return "" }

// DocumentText returns nothing, because extraction failed.
func DocumentText(*Result) string { return "" }

// BuildTables returns no tables, because extraction failed.
func BuildTables(*Result) *pdfdoc.Tables { return nil }
