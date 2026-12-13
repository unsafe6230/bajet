package bri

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

func tableHeader() pdfdoc.Row {
	// Below the customer band: the header row is still passed to the header
	// parser before the table is detected, so it must not sit in the left block.
	return row(260,
		word("Tanggal", 40, 0),
		word("Uraian", 120, 0),
		word("Teller", 300, 0),
		word("Debet", 380, 0),
		word("Kredit", 480, 0),
		word("Saldo", 580, 0),
	)
}

func headerRows() []pdfdoc.Row {
	return []pdfdoc.Row{
		row(100,
			word("Rekening", 35, 0), word(":", 60, 0), word("012345678901", 70, 0),
			word("01/07/26", 300, 0), word("-", 340, 0), word("31/07/26", 350, 0),
		),
		row(
			110,
			word("Nama", 35, 0),
			word("Produk", 60, 0),
			word(":", 95, 0),
			word("BRImo", 110, 0),
		),
		row(115, word("Valuta", 35, 0), word(":", 70, 0), word("IDR", 80, 0)),
		row(130, word("BUDI", 35, 0), word("SANTOSO", 80, 0)),
		row(160, word("JL", 35, 0), word("MERDEKA", 60, 0), word("NO", 100, 0), word("1", 120, 0)),
	}
}

func TestResultParsesHeaderAndTransactions(t *testing.T) {
	page := pdfdoc.Page{Page: 1, Rows: append(headerRows(),
		tableHeader(),
		row(220,
			word("01/07/26", 40, 0), word("SETORAN", 120, 0), word("TUNAI", 160, 0),
			word("12345", 300, 0), word("100,000.00", 380, 0), word("1,000,000.00", 580, 0),
		),
		// Continuation row: it belongs to the transaction above, which is why the
		// parser keeps a pointer and materialises the list at the end.
		row(230, word("BUNGA", 120, 0), word("BULAN", 160, 0)),
		row(240,
			word("02/07/26", 40, 0), word("10:15:30", 70, 0), word("TARIK", 120, 0),
			word("TUNAI", 160, 0), word("50,000.00", 480, 0), word("950,000.00", 580, 0),
		),
		// The summary must stop the statement, not overwrite the last row.
		row(260, word("SALDO", 40, 0), word("AWAL", 95, 0), word("1,100,000.00", 580, 0)),
	)}

	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}},
		scanpipe.Input{ID: "sha1", Filename: "bri.pdf", Size: 1234},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "012345678901" {
		t.Errorf("account number = %v", got.Info.AccountNumber)
	}
	if got.Info.Product == nil || *got.Info.Product != "BRImo" {
		t.Errorf("product = %v", got.Info.Product)
	}
	if got.Info.Periode == nil || *got.Info.Periode != "01/07/26 - 31/07/26" {
		t.Errorf("periode = %v", got.Info.Periode)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Errorf("currency = %v", got.Info.Currency)
	}
	if got.Info.CustomerName == nil || *got.Info.CustomerName != "BUDI SANTOSO" {
		t.Errorf("customer name = %v", got.Info.CustomerName)
	}
	if got.Info.CustomerAddress == nil || *got.Info.CustomerAddress != "JL MERDEKA NO 1" {
		t.Errorf("customer address = %v", got.Info.CustomerAddress)
	}

	if got.TransactionCount != 2 || len(got.Transactions) != 2 {
		t.Fatalf("transactions = %d, want 2", got.TransactionCount)
	}
	first := got.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-07-01T00:00:00" {
		t.Errorf("first date = %v", first.TransactionDate)
	}
	if first.Description != "SETORAN TUNAI BUNGA BULAN" {
		t.Errorf("first description = %q", first.Description)
	}
	if first.TellerID != "12345" {
		t.Errorf("first teller = %q", first.TellerID)
	}
	if first.DebitAmount != 100000 || first.CreditAmount != 0 || first.RunningBalance != 1000000 {
		t.Errorf("first amounts = %+v", first)
	}

	second := got.Transactions[1]
	if second.TransactionDate == nil || *second.TransactionDate != "2026-07-02T10:15:30" {
		t.Errorf("second date = %v", second.TransactionDate)
	}
	if second.CreditAmount != 50000 || second.DebitAmount != 0 || second.RunningBalance != 950000 {
		t.Errorf("second amounts = %+v", second)
	}

	if got.TotalDebit != 1 || got.TotalCredit != 1 {
		t.Errorf("counts = debit %d credit %d", got.TotalDebit, got.TotalCredit)
	}
	if got.TotalDebitAmount != 100000 || got.TotalCreditAmount != 50000 {
		t.Errorf("totals = debit %v credit %v", got.TotalDebitAmount, got.TotalCreditAmount)
	}
	// Opening balance is the first running balance with the first movement undone.
	if got.OpeningBalance != 1100000 {
		t.Errorf("opening balance = %v, want 1100000", got.OpeningBalance)
	}
	if got.ClosingBalance != 950000 {
		t.Errorf("closing balance = %v, want 950000", got.ClosingBalance)
	}
	if got.PDFMetadata == nil || got.PDFMetadata.FileHashSHA1 == nil ||
		*got.PDFMetadata.FileHashSHA1 != "sha1" {
		t.Errorf("metadata = %+v", got.PDFMetadata)
	}
}

// The table header is repeated on every page and the "inside the table" flag is
// reset there; without that, a multi-page statement loses every page after the
// first summary.
func TestResultContinuesOnLaterPages(t *testing.T) {
	first := pdfdoc.Page{Page: 1, Rows: append(
		headerRows(),
		tableHeader(),
		row(
			220,
			word("01/07/26", 40, 0),
			word("SETOR", 120, 0),
			word("10,000.00", 380, 0),
			word("1,010,000.00", 580, 0),
		),
	)}
	second := pdfdoc.Page{Page: 2, Rows: []pdfdoc.Row{
		tableHeader(),
		row(
			220,
			word("02/07/26", 40, 0),
			word("TARIK", 120, 0),
			word("10,000.00", 480, 0),
			word("1,000,000.00", 580, 0),
		),
	}}

	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{first, second}, PageCount: 2}},
		scanpipe.Input{ID: "sha1", Filename: "bri.pdf", Size: 1},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)
	if got.TransactionCount != 2 {
		t.Fatalf("transactions = %d, want 2", got.TransactionCount)
	}
	// Header fields come from page 1 only, so they are not empty here.
	if got.Info.AccountNumber == nil {
		t.Error("account number lost on the second page")
	}
	if got.OpeningBalance != 1020000 {
		t.Errorf("opening balance = %v, want 1020000", got.OpeningBalance)
	}
}

func TestResultRequiresLayout(t *testing.T) {
	_, err := Parser{}.Result(scanpipe.Text{Body: "plain text"}, scanpipe.Input{})
	if !errors.Is(err, ErrNoLayout) {
		t.Fatalf("err = %v, want ErrNoLayout", err)
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]float64{
		"6,750.00":      6750,
		"41,818,711.00": 41818711,
		"0.00":          0,
		"":              0,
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
	if _, err := parseAmount("-"); err == nil {
		t.Error("dash should not parse as an amount")
	}
}

func TestValidatorFlagsBrokenBalance(t *testing.T) {
	statement := Statement{
		Info:             BankInfo{},
		TransactionCount: 2,
		Transactions: []Transaction{
			{DebitAmount: 100, RunningBalance: 1000},
			{CreditAmount: 100, RunningBalance: 1200},
		},
		OpeningBalance: 900,
		ClosingBalance: 1200,
		TotalDebit:     1, TotalDebitAmount: 100,
		TotalCredit: 1, TotalCreditAmount: 100,
	}
	issues := Validator{}.Validate(statement)
	var found bool
	for _, issue := range issues {
		if issue.Field == "transactions[1].running_balance" && issue.Severity == "warning" {
			found = true
		}
		if issue.Field == "info.account_number" && issue.Severity != "warning" {
			t.Errorf("missing header field should be a warning, got %q", issue.Severity)
		}
	}
	if !found {
		t.Fatalf("expected a running balance warning, got %+v", issues)
	}
}
