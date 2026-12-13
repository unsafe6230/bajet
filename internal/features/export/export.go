// Package export writes a whole budget as portable CSV (a zip of one file per
// table) or one streaming JSON document. Money leaves as decimal strings; no
// float appears on this path.
package export

import "fmt"

const (
	Version  = "1"
	pageSize = 500
)

type Format string

const (
	FormatCSV  Format = "csv"
	FormatJSON Format = "json"
)

var (
	ErrBudgetNotFound = fmt.Errorf("export: anggaran tidak ditemukan")
	ErrFormat         = fmt.Errorf("export: format harus csv atau json")
)
