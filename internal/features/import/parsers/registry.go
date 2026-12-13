package parsers

import (
	"fmt"
	"sort"

	estatement "bajet/internal/features/import"
	"bajet/internal/features/import/parsers/bca"
	"bajet/internal/features/import/parsers/bjb"
	"bajet/internal/features/import/parsers/bni"
	"bajet/internal/features/import/parsers/bpddiy"
	"bajet/internal/features/import/parsers/bri"
	"bajet/internal/features/import/parsers/cimb"
	"bajet/internal/features/import/parsers/danamon"
	"bajet/internal/features/import/parsers/kanti"
	"bajet/internal/features/import/parsers/mandiri"
	"bajet/internal/features/import/parsers/maybank"
	"bajet/internal/features/import/parsers/ocbc"
	"bajet/internal/features/import/parsers/permata"
	"bajet/internal/platform/scanpipe"
)

// ParseFunc reads one bank's statement from already-extracted text.
type ParseFunc func(scanpipe.Text, scanpipe.Input) (estatement.Statement, error)

var registry = map[string]ParseFunc{
	"bca":     bca.Parse,
	"bjb":     bjb.Parse,
	"bni":     bni.Parse,
	"bpddiy":  bpddiy.Parse,
	"bri":     bri.Parse,
	"cimb":    cimb.Parse,
	"danamon": danamon.Parse,
	"kanti":   kanti.Parse,
	"mandiri": mandiri.Parse,
	"maybank": maybank.Parse,
	"ocbc":    ocbc.Parse,
	"permata": permata.Parse,
}

// Parse runs the parser for a bank Detect chose.
func Parse(bank string, text scanpipe.Text, in scanpipe.Input) (estatement.Statement, error) {
	parse, ok := registry[bank]
	if !ok {
		return estatement.Statement{}, fmt.Errorf("parsers: tidak ada profil bank %q", bank)
	}
	return parse(text, in)
}

// Banks lists every profile, sorted, so a client can offer the choice when
// detection is ambiguous.
func Banks() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
