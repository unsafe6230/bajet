// Command apicheck validates api/openapi.yaml before it reaches clients.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/getkin/kin-openapi/openapi3"
)

const specPath = "api/openapi.yaml"

func main() {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false

	doc, err := loader.LoadFromFile(specPath)
	if err != nil {
		fail(fmt.Errorf("load %s: %w", specPath, err))
	}
	if err := doc.Validate(context.Background()); err != nil {
		fail(fmt.Errorf("validate %s: %w", specPath, err))
	}
	if doc.Paths.Len() == 0 {
		fail(fmt.Errorf("%s declares no paths", specPath))
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "apicheck: %v\n", err)
	os.Exit(1)
}
