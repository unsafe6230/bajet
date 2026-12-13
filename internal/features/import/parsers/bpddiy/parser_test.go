package bpddiy

import (
	"errors"
	"strings"
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x0 + 10, Top: top, Bottom: top + 10}
}

func row(top float64, words ...pdfdoc.Word) pdfdoc.Row {
	for index := range words {
		words[index].Top = top
		words[index].Bottom = top + 10
	}
	parts := make([]string, 0, len(words))
	for _, item := range words {
		parts = append(parts, item.Text)
	}
	return pdfdoc.Row{Content: strings.Join(parts, " "), Words: words}
}

func samplePage() pdfdoc.Page {
	return pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(
			88,
			word("No.", 60, 0),
			word("Rekening", 90, 0),
			word(":", 150, 0),
			word("0012345678901", 180, 0),
		),
		row(105, word("Mata", 60, 0), word("Uang", 100, 0), word("IDR", 180, 0)),
		row(122, word("Bulan", 60, 0), word("Januari", 180, 0), word("2026", 250, 0)),
		row(180,
			word("TGL", 45, 0), word("TRANSAKSI", 118, 0), word("KETERANGAN", 150, 0),
			word("DEBET", 277, 0), word("KREDIT", 379, 0), word("SALDO", 474, 0),
		),
		// A description line printed above the row that carries the date.
		row(200, word("TRANSFER", 120, 0), word("ANTAR", 180, 0), word("BANK", 220, 0)),
		row(214,
			word("01-Jan-2026", 46, 0), word("SETOR", 120, 0), word("TUNAI", 160, 0),
			word("500.000,00", 380, 0), word("1.500.000,00", 474, 0),
		),
		row(228,
			word("02-Jan-2026", 46, 0), word("TARIK", 120, 0), word("TUNAI", 160, 0),
			word("250.000,00", 277, 0), word("1.250.000,00", 474, 0),
		),
		row(240, word("BUNGA", 120, 0)),
	}}
}

func TestResultParsesHeaderAndTransactions(t *testing.T) {
	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{samplePage()}, PageCount: 1}},
		scanpipe.Input{ID: "sha1", Filename: "bpddiy.pdf", Size: 42},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "0012345678901" {
		t.Errorf("account = %v", got.Info.AccountNumber)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Errorf("currency = %v", got.Info.Currency)
	}
	if got.Info.Periode == nil || *got.Info.Periode != "Januari 2026" {
		t.Errorf("periode = %v", got.Info.Periode)
	}

	if got.TransactionCount != 2 {
		t.Fatalf("transactions = %d, want 2", got.TransactionCount)
	}
	first := got.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-01-01T00:00:00" {
		t.Errorf("first date = %v", first.TransactionDate)
	}
	if first.Amount != 500000 || !first.IsCredit {
		t.Errorf("first amount = %v credit=%v", first.Amount, first.IsCredit)
	}
	// The description continues on the row after the second date, so it lands
	// on the second transaction, not the first.
	if first.Description != "SETOR TUNAI" {
		t.Errorf("first description = %q", first.Description)
	}
	second := got.Transactions[1]
	if second.Amount != 250000 || second.IsCredit {
		t.Errorf("second amount = %v credit=%v", second.Amount, second.IsCredit)
	}
	if second.Description != "TARIK TUNAI BUNGA" {
		t.Errorf("second description = %q", second.Description)
	}
	if second.RunningBalance != 1250000 {
		t.Errorf("second balance = %v", second.RunningBalance)
	}
	if got.OpeningBalance != 1000000 {
		t.Errorf("opening = %v, want 1000000", got.OpeningBalance)
	}
	if got.TotalCredit != 1 || got.TotalDebit != 1 {
		t.Errorf("counts = %d/%d", got.TotalCredit, got.TotalDebit)
	}
}

// The month lookup is case-sensitive on purpose: the legacy map was, so an
// uppercase month loses its transaction rather than being repaired.
func TestParseDateWordIsCaseSensitive(t *testing.T) {
	if _, ok := parseDateWord("01-Jan-2026"); !ok {
		t.Error("mixed-case month should parse")
	}
	if _, ok := parseDateWord("01-JAN-2026"); ok {
		t.Error("uppercase month should not parse")
	}
	if _, ok := parseDateWord("32-Jan-2026"); ok {
		t.Error("day 32 should not parse")
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]float64{
		"396.545.691,00": 396545691,
		"6.500,00":       6500,
		"0,00":           0,
		"-":              0,
	}
	for input, want := range cases {
		got, err := parseAmount(input)
		if err != nil {
			t.Fatalf("parseAmount(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("parseAmount(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestResultRequiresLayout(t *testing.T) {
	_, err := Parser{}.Result(scanpipe.Text{Body: "plain"}, scanpipe.Input{})
	if !errors.Is(err, ErrNoLayout) {
		t.Fatalf("err = %v, want ErrNoLayout", err)
	}
}
