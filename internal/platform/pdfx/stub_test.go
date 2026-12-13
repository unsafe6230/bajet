//go:build pdf_oxide_stub

package pdfx

import (
	"errors"
	"strings"
	"testing"
)

func TestStubNamesTheRecipe(t *testing.T) {
	_, err := ExtractBytes(nil, "", 2.0)
	if !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("ExtractBytes error = %v, want ErrNotInstalled", err)
	}
	if !strings.Contains(err.Error(), "just pdf-flags") {
		t.Errorf("error %q does not name `just pdf-flags`", err)
	}
}
