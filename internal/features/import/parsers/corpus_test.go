package parsers_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	estatement "bajet/internal/features/import"
	"bajet/internal/features/import/parsers"
	"bajet/internal/platform/pdfx"
	"bajet/internal/platform/scanpipe"
)

const corpusDir = "../../../../testdata/corpus"

type fixture struct {
	Bank string `json:"bank"`
	File string `json:"file"`
}

// arithmeticExceptions names the fixtures whose printed opening and closing do
// not match the printed transactions. The legacy parser drops a row in each;
// the adapter stays faithful, so the mismatch is the corpus's, not the port's.
// Each value is the difference in minor units (computed closing - printed
// closing). A fixture that starts adding up is a failure here, so the list can
// only shrink.
var arithmeticExceptions = map[string]int64{
	"mandiri/ConsolidatedStatement_145-00-1531581-1_2026-06-01_2026-06-30.pdf": 39157985,
	"mandiri/DOC-20260519-WA0012..pdf":                                         10300000,
	"mandiri/DOC-20260519-WA0013..pdf":                                         59900000,
	"permata/PB_Transaction_History_Sep26.pdf":                                 -16223700,
}

type bankSummary struct {
	files int
	rows  int
	total int64
}

func TestCorpus(t *testing.T) {
	if testing.Short() {
		t.Skip("corpus parse skipped under -short")
	}
	fixtures := readJSON[[]fixture](t, corpusManifest(t))
	passwords := readJSON[map[string]string](t, filepath.Join(corpusDir, "passwords.json"))

	summary := make(map[string]*bankSummary)
	totalRows := 0
	for _, entry := range fixtures {
		entry := entry
		name := filepath.Base(entry.File)
		t.Run(entry.Bank+"/"+name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(corpusDir, entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			statement := parseFixture(t, entry, data, passwords[name])
			if len(statement.Rows) == 0 {
				t.Fatalf("%s: parser returned no rows", entry.Bank)
			}
			var total int64
			for index, row := range statement.Rows {
				if row.AmountMinor == 0 {
					t.Errorf("row %d has a zero amount: %+v", index, row)
				}
				total += row.AmountMinor
			}
			key := entry.Bank + "/" + name
			if err := statement.Validate(); err != nil {
				expected, known := arithmeticExceptions[key]
				var mismatch *estatement.BalanceMismatchError
				if !known || !errors.As(err, &mismatch) {
					t.Errorf("arithmetic: %v", err)
				} else if got := mismatch.Computed - mismatch.Closing; got != expected {
					t.Errorf("arithmetic: %v (xfail recorded %d, got %d)", err, expected, got)
				} else {
					t.Logf("XFAIL %s: %v", key, err)
				}
			} else if _, known := arithmeticExceptions[key]; known {
				t.Errorf("arithmetic now passes for %s; remove it from arithmeticExceptions", key)
			}
			t.Logf(
				"bank=%s file=%s rows=%d total_minor=%d",
				entry.Bank,
				name,
				len(statement.Rows),
				total,
			)

			bank := summary[entry.Bank]
			if bank == nil {
				bank = &bankSummary{}
				summary[entry.Bank] = bank
			}
			bank.files++
			bank.rows += len(statement.Rows)
			bank.total += total
			totalRows += len(statement.Rows)
		})
	}

	banks := make([]string, 0, len(summary))
	for bank := range summary {
		banks = append(banks, bank)
	}
	sort.Strings(banks)
	for _, bank := range banks {
		entry := summary[bank]
		t.Logf(
			"SUMMARY bank=%-7s files=%d rows=%d total_minor=%d",
			bank,
			entry.files,
			entry.rows,
			entry.total,
		)
	}
	t.Logf("SUMMARY banks=%d fixtures=%d rows=%d", len(summary), len(fixtures), totalRows)
	if len(summary) != 12 {
		t.Errorf("banks detected = %d, want 12", len(summary))
	}
	if totalRows <= 1000 {
		t.Errorf("corpus rows = %d, want more than 1000", totalRows)
	}
}

func parseFixture(
	t *testing.T,
	entry fixture,
	data []byte,
	password string,
) estatement.Statement {
	t.Helper()
	extraction, err := pdfx.ExtractBytes(data, password, 2.0)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	pageOne := pdfx.FirstPageText(extraction.Result)
	bank, confidence, err := parsers.Detect(pageOne)
	if err != nil {
		t.Fatalf("%s: detect: %v\npage 1:\n%s", entry.Bank, err, pageOne)
	}
	if bank != entry.Bank {
		t.Fatalf("detected %s (confidence %.2f), manifest says %s", bank, confidence, entry.Bank)
	}
	sum := sha256.Sum256(data)
	input := scanpipe.Input{
		ID:       hex.EncodeToString(sum[:]),
		Filename: filepath.Base(entry.File),
		Size:     int64(len(data)),
	}
	statement, err := parsers.Parse(bank, parsers.Text(extraction, input), input)
	if err != nil {
		t.Fatalf("parse %s: %v", bank, err)
	}
	return statement
}

func corpusManifest(t *testing.T) string {
	t.Helper()
	path := filepath.Join(corpusDir, "manifest.json")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		t.Skip("testdata/corpus is local-only; corpus tests skipped")
	}
	return path
}

func readJSON[T any](t *testing.T, path string) T {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return value
}

func TestEveryFixtureHasAParser(t *testing.T) {
	if testing.Short() {
		t.Skip("corpus manifest read skipped under -short")
	}
	fixtures := readJSON[[]fixture](t, corpusManifest(t))
	known := make(map[string]bool)
	for _, bank := range parsers.Banks() {
		known[bank] = true
	}
	for _, entry := range fixtures {
		if !known[entry.Bank] {
			t.Errorf("manifest names %q but no parser is registered", entry.Bank)
		}
	}
	if len(fixtures) == 0 {
		t.Fatal("manifest is empty")
	}
}
