// Package scanpipe holds the shapes an e-statement parser speaks: the text a
// reader produces, the upload it came from, and the validator findings the
// review screen shows.
//
// Only the types the statement parsers use live here. The upload queue,
// persistence and HTTP handler belong to the slice that owns them (P5b), not to
// the parsers, which are pure functions of a document.
package scanpipe

import "bajet/internal/platform/pdfdoc"

// Text is what a reader produces and a parser consumes.
type Text struct {
	Body      string
	Pages     int
	Lines     int
	ElapsedMS int64
	// Barcode and QRCode come from the extractor, never from the text: a
	// model must not infer a barcode from words that mention one.
	Barcode bool
	QRCode  bool
	// Layout carries words with coordinates for parsers that read columns.
	// It is nil for every source that only has plain text.
	Layout *pdfdoc.Layout
	// Tables carries bordered tables as a grid, for parsers whose columns wrap
	// independently and cannot be aligned from words alone. It is nil unless the
	// source asked for it.
	Tables *pdfdoc.Tables
}

// Parser holds the words for one document type.
type Parser interface {
	// System is the system message: field list, format, fallbacks.
	System() string
	// Prompt wraps the extracted text for the user message.
	Prompt(text Text) string
	// Decode reads the model answer into the slice's result value. The value
	// is what gets stored as JSON and returned to the client.
	Decode(answer string) (any, error)
}

// Input describes the upload a result belongs to. Slices that report file
// identity (size, hash) read it here instead of re-reading the bytes.
type Input struct {
	// ID is the content hash the runner assigned, which is also the legacy
	// file_id clients poll with.
	ID       string
	Filename string
	Size     int64
}

// Direct is implemented by parsers that read the text themselves instead of
// asking a model. A deterministic parser must not fall through to the model:
// statement amounts are exact numbers, and a model that misreads one digit
// produces a result that still looks plausible.
type Direct interface {
	Result(text Text, in Input) (any, error)
}

// Validator optionally inspects and repairs a decoded result. It returns the
// issues it found; mutations are allowed and expected.
type Validator interface {
	Validate(result any) []Issue
}

// Issue is one validation finding, shaped like the legacy responses.
type Issue struct {
	Field    string `json:"field"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}
