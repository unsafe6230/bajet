package permata

import (
	"errors"

	"bajet/internal/platform/scanpipe"
)

// System, Prompt and Decode exist only because scanpipe.Parser is the shape a
// source hands to the runner. Statements are parsed by Result, which the runner
// prefers; reaching these would mean a wiring mistake.
func (Parser) System() string { return "" }

func (Parser) Prompt(scanpipe.Text) string { return "" }

func (Parser) Decode(string) (any, error) {
	return nil, errors.New("permata: statements are parsed from the layout, not prompted")
}
