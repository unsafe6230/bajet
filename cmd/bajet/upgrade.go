package main

import (
	"fmt"
	"io"

	"bajet/docs"
)

func runUpgradeNotes(_ []string, stdout io.Writer) int {
	if _, err := fmt.Fprint(stdout, docs.UpgradeNotes); err != nil {
		return 1
	}
	return 0
}
