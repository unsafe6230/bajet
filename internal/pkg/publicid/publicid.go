// Package publicid creates opaque identifiers exposed on the wire.
package publicid

import (
	"fmt"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

// New returns a URL-safe identifier that is not a row id.
func New() (string, error) {
	id, err := gonanoid.Generate(alphabet, 24)
	if err != nil {
		return "", fmt.Errorf("generate public id: %w", err)
	}
	return id, nil
}
