package bni

import (
	"encoding/json"
	"os"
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

// The retail template used to have no fixture — every BNI sample on hand was
// corporate or a transaction inquiry — so its behaviour was pinned by a
// synthetic page. TestParseRetailFixture now covers the real shape.
func TestParseRetailKeepsLegacySemantics(t *testing.T) {
	page := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(105, word("BUDI", 40, 0), word("SANTOSO", 90, 0)),
		row(130, word("JL", 40, 0), word("MERDEKA", 70, 0), word("1", 140, 0)),
		row(200,
			word("Tanggal", 60, 0), word("Rincian", 150, 0),
			word("Nominal", 400, 0), word("Saldo", 520, 0),
		),
		row(220,
			word("01", 60, 0), word("jan", 80, 0), word("2026", 110, 0),
			word("SETOR", 150, 0), word("TUNAI", 200, 0), word("1,500,000", 400, 0),
		),
		// A row without a date is read as the amount/balance row of the
		// transaction above, and it replaces the amount it already had. That is
		// the legacy behaviour; changing it would silently change the totals.
		row(232, word("500,000", 400, 0), word("2,000,000", 520, 0)),
	}}

	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}},
		scanpipe.Input{ID: "sha1", Filename: "bni.pdf", Size: 1},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)
	if got.TransactionCount != 1 {
		t.Fatalf("transactions = %d, want 1", got.TransactionCount)
	}
	transaction := got.Transactions[0]
	if transaction.TransactionDate == nil || *transaction.TransactionDate != "2026-01-01T00:00:00" {
		t.Errorf("date = %v", transaction.TransactionDate)
	}
	if transaction.Description != "SETOR TUNAI" {
		t.Errorf("description = %q", transaction.Description)
	}
	if transaction.Amount != 500000 || transaction.RunningBalance != 2000000 {
		t.Errorf(
			"amount/balance = %v/%v, want 500000/2000000",
			transaction.Amount,
			transaction.RunningBalance,
		)
	}
	if got.Info.CustomerName == nil || *got.Info.CustomerName != "BUDI SANTOSO" {
		t.Errorf("customer name = %v", got.Info.CustomerName)
	}
	if got.Info.CustomerAddress == nil || *got.Info.CustomerAddress != "JL MERDEKA 1" {
		t.Errorf("customer address = %v", got.Info.CustomerAddress)
	}
}

func TestCorporateCellsClassifyByContent(t *testing.T) {
	cell := func(value string) *string { return &value }
	cells := pdfdoc.TableRow{
		cell("01/04/2026 10.30.00"),
		cell("123456"),
		cell("K"),
		cell("1,500,000.00"),
		cell("2,000,000.00"),
		cell("TRANSFER MASUK"),
	}

	postingDate, amount, balance, dbcr, description := corporateCells(cells)
	if postingDate != "01/04/2026 10.30.00" {
		t.Errorf("posting date = %q", postingDate)
	}
	if amount != "1,500,000.00" || balance != "2,000,000.00" {
		t.Errorf("amount/balance = %q/%q", amount, balance)
	}
	if dbcr != "K" {
		t.Errorf("dbcr = %q", dbcr)
	}
	if description != "TRANSFER MASUK" {
		t.Errorf("description = %q", description)
	}
}

// The corporate template is detected before the retail one, because a corporate
// page keeps the retail header words out of the way but not the other way
// around.
func TestTemplatePrecedence(t *testing.T) {
	inquiry := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(100, word("post", 60, 0), word("date", 110, 0), word("branch", 160, 0),
			word("description", 220, 0), word("amount", 300, 0), word("balance", 400, 0)),
	}}
	corporate := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(100, word("Posting", 60, 0), word("Date", 110, 0), word("Effective", 160, 0),
			word("Journal", 220, 0), word("Balance", 300, 0)),
	}}
	retail := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(
			100,
			word("Tanggal", 60, 0),
			word("Rincian", 150, 0),
			word("Nominal", 400, 0),
			word("Saldo", 520, 0),
		),
	}}

	if !hasTransactionInquiryHeader([]pdfdoc.Page{inquiry}) {
		t.Error("inquiry header not detected")
	}
	if !hasCorporateHeader([]pdfdoc.Page{corporate}) {
		t.Error("corporate header not detected")
	}
	if hasCorporateHeader([]pdfdoc.Page{retail}) ||
		hasTransactionInquiryHeader([]pdfdoc.Page{retail}) {
		t.Error("retail page matched a specialised template")
	}
}

// loadFixtureLayout reads a layout the sidecar extracted from a real statement.
// The words and coordinates are what pdfplumber reported, so this pins the
// parser against the document shape that reaches production, not against a
// hand-built page.
func loadFixtureLayout(t *testing.T, path string) pdfdoc.Layout {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var layout pdfdoc.Layout
	if err := json.Unmarshal(raw, &layout); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return layout
}

// TestParseRetailFixture is the August 2026 TAPLUS statement in testdata: two
// transaction lines per record — the date and amount never share a row — and a
// period that crosses a page break. The totals printed in the header have to
// agree with the transactions we rebuild, or the statement was misread.
func TestParseRetailFixture(t *testing.T) {
	layout := loadFixtureLayout(t, "testdata/bni_retail_2034760912.layout.json")

	result, err := Parser{}.Result(
		scanpipe.Text{Layout: &layout},
		scanpipe.Input{ID: "sha1", Filename: "BNI_2034760912_Mutasi_Agustus_2026.pdf", Size: 48172},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	statement := result.(Statement)

	if got := statement.Info; got.Product == nil || *got.Product != "TAPLUS" {
		t.Errorf("product = %v", got.Product)
	}
	if got := statement.Info; got.AccountNumber == nil || *got.AccountNumber != "2034760912" {
		t.Errorf("account number = %v", got.AccountNumber)
	}
	if got := statement.Info; got.Periode == nil || *got.Periode != "1 - 31 Agustus 2026" {
		t.Errorf("periode = %v", got.Periode)
	}
	if got := statement.Info; got.Currency == nil || *got.Currency != "IDR" {
		t.Errorf("currency = %v", got.Currency)
	}
	if got := statement.Info; got.Branch == nil || *got.Branch != "RENON" {
		t.Errorf("branch = %v", got.Branch)
	}
	if got := statement.Info; got.CustomerName == nil || *got.CustomerName != "NI WAYAN SUARTINI" {
		t.Errorf("customer name = %v", got.CustomerName)
	}
	if got := statement.Info; got.CustomerAddress == nil ||
		!strings.Contains(*got.CustomerAddress, "KARANGASEM") {
		t.Errorf("customer address = %v", got.CustomerAddress)
	}

	// The header block on page 1 prints these four numbers; they are the ground
	// truth for the page, so a parser change that drifts shows up here first.
	if statement.TransactionCount != 16 || len(statement.Transactions) != 16 {
		t.Fatalf("transactions = %d, want 16", statement.TransactionCount)
	}
	if statement.TotalCredit != 3 || statement.TotalDebit != 13 {
		t.Errorf(
			"credit/debit counts = %d/%d, want 3/13",
			statement.TotalCredit,
			statement.TotalDebit,
		)
	}
	if statement.OpeningBalance != 498306 {
		t.Errorf("opening balance = %v, want 498306", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 10027863 {
		t.Errorf("closing balance = %v, want 10027863", statement.ClosingBalance)
	}
	if statement.TotalCreditAmount != 99675085 {
		t.Errorf("total credit = %v, want 99675085", statement.TotalCreditAmount)
	}
	if statement.TotalDebitAmount != 90145528 {
		t.Errorf("total debit = %v, want 90145528", statement.TotalDebitAmount)
	}

	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-08-02T00:00:00" {
		t.Errorf("first date = %v", first.TransactionDate)
	}
	if first.Description != "Lainnya\nTRANSFER DARI" {
		t.Errorf("first description = %q", first.Description)
	}
	if first.Amount != 3675085 || !first.IsCredit || first.RunningBalance != 4173391 {
		t.Errorf("first transaction = %+v", first)
	}

	// This pair straddles the page break: the debit closes page 1 and its fee
	// opens page 2, so a parser that resets state per page loses one of them.
	pageBreak := statement.Transactions[10]
	if pageBreak.Amount != 85000000 || pageBreak.IsCredit || pageBreak.RunningBalance != 10247863 {
		t.Errorf("page break transaction = %+v", pageBreak)
	}
	fee := statement.Transactions[11]
	if fee.TransactionDate == nil || *fee.TransactionDate != "2026-08-24T00:00:00" {
		t.Errorf("page break fee date = %v", fee.TransactionDate)
	}
	if fee.Description != "Biaya\nTransfer BI-FAST" || fee.Amount != 2500 || fee.IsCredit {
		t.Errorf("page break fee = %+v", fee)
	}

	last := statement.Transactions[len(statement.Transactions)-1]
	if last.Description != "Biaya\nAdmin Kartu" || last.Amount != 4000 ||
		last.RunningBalance != 10027863 {
		t.Errorf("last transaction = %+v", last)
	}
}

// A nine-figure amount is wider than the amount column, so it starts left of
// the column boundary and used to be read as description text, leaving the
// transaction at zero and the header totals 100,000,000 short. A nine-digit
// account (the same statement's header) used to fail the ten-digit pattern.
func TestInquiryLongAmountAndShortAccount(t *testing.T) {
	page := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(250, pdfdoc.Word{Text: "263622614", X0: 223, X1: 273.04},
			pdfdoc.Word{Text: "/", X0: 275.82, X1: 278.60},
			pdfdoc.Word{Text: "BPR", X0: 281.38, X1: 301.94},
			pdfdoc.Word{Text: "SARASWATI", X0: 304.72, X1: 363.62},
			pdfdoc.Word{Text: "EKABUMI", X0: 366.40, X1: 411.41},
			pdfdoc.Word{Text: "PT", X0: 492.03, X1: 504.81},
			pdfdoc.Word{Text: "(", X0: 507.59, X1: 510.92},
			pdfdoc.Word{Text: "IDR", X0: 513.70, X1: 530.92},
			pdfdoc.Word{Text: ")", X0: 533.70, X1: 537.03}),
		row(350, word("post", 60, 0), word("date", 110, 0), word("branch", 160, 0),
			word("description", 220, 0), word("amount", 300, 0), word("balance", 400, 0)),
		row(361,
			pdfdoc.Word{Text: "21/08/2026", X0: 61, X1: 111.04},
			pdfdoc.Word{Text: "TARIK", X0: 312, X1: 341.45},
			pdfdoc.Word{Text: "TUNAI", X0: 344.23, X1: 374.23},
			pdfdoc.Word{Text: "100,000,000.00", X0: 595.50, X1: 665},
			pdfdoc.Word{Text: "D", X0: 687.89, X1: 695.11},
			pdfdoc.Word{Text: "159,497,593.00", X0: 742.50, X1: 812}),
	}}

	result, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}},
		scanpipe.Input{ID: "sha1", Filename: "bni.pdf", Size: 1},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	statement := result.(Statement)

	if got := statement.Info; got.AccountNumber == nil || *got.AccountNumber != "263622614" {
		t.Errorf("account number = %v", got.AccountNumber)
	}
	if got := statement.Info; got.Currency == nil || *got.Currency != "IDR" {
		t.Errorf("currency = %v", got.Currency)
	}
	if len(statement.Transactions) != 1 {
		t.Fatalf("transactions = %d, want 1", len(statement.Transactions))
	}
	transaction := statement.Transactions[0]
	if transaction.Amount != 100000000 || transaction.IsCredit {
		t.Errorf(
			"amount/credit = %v/%v, want 100000000/false",
			transaction.Amount,
			transaction.IsCredit,
		)
	}
	if transaction.RunningBalance != 159497593 {
		t.Errorf("balance = %v", transaction.RunningBalance)
	}
	if transaction.Description != "TARIK TUNAI" {
		t.Errorf("description = %q", transaction.Description)
	}
}
