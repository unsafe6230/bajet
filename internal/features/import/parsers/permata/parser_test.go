package permata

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

func samplePages() []pdfdoc.Page {
	page1 := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(
			480,
			word(
				"I",
				100,
				0,
			),
			word("NYOMAN", 140, 0),
			word("BENDI", 230, 0),
			word("PRANATA", 330, 0),
			word("01", 520, 0),
			word("JANUARI", 540, 0),
			word("2026", 620, 0),
			word("-", 660, 0),
			word("31", 680, 0),
			word("JANUARI", 700, 0),
			word("2026", 780, 0),
		),
		row(560, word("BR", 100, 0), word("KENGETAN", 140, 0)),
		row(580, word("SINGAKERTA", 100, 0), word("UBUD", 240, 0)),
		row(600, word("GIANYAR", 100, 0), word("80571", 240, 0)),
	}}
	page2 := pdfdoc.Page{Page: 2, Rows: []pdfdoc.Row{
		row(100, word("No.CIF", 100, 0), word("1234567890", 160, 0)),
		row(120, word("No.", 100, 0), word("Rekening", 130, 0), word("123456789", 200, 0)),
		row(140, word("Cabang", 100, 0), word("DENPASAR", 160, 0)),
		row(160, word("Mata", 100, 0), word("Uang", 140, 0), word("IDR", 180, 0)),
		row(
			180,
			word("Tanggal", 100, 0),
			word("Laporan", 160, 0),
			word("1", 220, 0),
			word("FEBRUARI", 240, 0),
			word("2026", 330, 0),
		),
		row(
			970,
			word("Nama", 100, 0),
			word("Produk", 140, 0),
			word("Tab", 360, 0),
			word("iB", 400, 0),
			word("Payrl", 430, 0),
		),
	}}
	page3 := pdfdoc.Page{Page: 3, Rows: []pdfdoc.Row{
		row(
			300,
			word("Tgl", 85, 0),
			word("Trx.", 120, 0),
			word("Valuta", 260, 0),
			word(
				"Uraian",
				425,
				0,
			),
			word("Debet", 1110, 0),
			word("Kredit", 1450, 0),
			word("Saldo", 1800, 0),
		),
		row(320,
			word("15/02", 85, 0), word("15/02", 260, 0), word("TRANSFER", 425, 0),
			word("MASUK", 600, 0), word("1.000.000,00", 1450, 0), word("5.000.000,00", 1800, 0),
		),
		row(340, word("BUNGA", 425, 0), word("BULAN", 500, 0)),
		row(360, word("SALDO", 85, 0), word("AWAL", 140, 0)),
		row(380, word("Total", 85, 0), word("5.000.000,00", 1800, 0)),
	}}
	return []pdfdoc.Page{page1, page2, page3}
}

func TestResultParsesHeaderAndTransactions(t *testing.T) {
	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: samplePages(), PageCount: 3}},
		scanpipe.Input{ID: "sha1", Filename: "permata.pdf", Size: 99},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	checks := map[string]*string{
		"account":  got.Info.AccountNumber,
		"cif":      got.Info.CIFNumber,
		"cabang":   got.Info.Cabang,
		"currency": got.Info.Currency,
		"product":  got.Info.Product,
		"periode":  got.Info.Periode,
		"name":     got.Info.CustomerName,
		"address":  got.Info.CustomerAddress,
		"report":   got.Info.ReportDate,
	}
	for label, value := range checks {
		if value == nil {
			t.Errorf("%s is nil", label)
		}
	}
	if got.Info.CustomerName != nil && *got.Info.CustomerName != "I NYOMAN BENDI PRANATA" {
		t.Errorf("customer name = %q", *got.Info.CustomerName)
	}
	if got.Info.Periode != nil && *got.Info.Periode != "01 JANUARI 2026 - 31 JANUARI 2026" {
		t.Errorf("periode = %q", *got.Info.Periode)
	}
	if got.Info.CustomerAddress != nil &&
		*got.Info.CustomerAddress != "BR KENGETAN SINGAKERTA UBUD GIANYAR 80571" {
		t.Errorf("address = %q", *got.Info.CustomerAddress)
	}
	if got.Info.ReportDate != nil && *got.Info.ReportDate != "2026-02-01T00:00:00" {
		t.Errorf("report date = %q", *got.Info.ReportDate)
	}

	if got.TransactionCount != 1 {
		t.Fatalf("transactions = %d, want 1", got.TransactionCount)
	}
	transaction := got.Transactions[0]
	if transaction.TransactionDate == nil || *transaction.TransactionDate != "2026-02-15T00:00:00" {
		t.Errorf("date = %v", transaction.TransactionDate)
	}
	if transaction.ValutaDate == nil || *transaction.ValutaDate != "2026-02-15T00:00:00" {
		t.Errorf("valuta date = %v", transaction.ValutaDate)
	}
	if transaction.Description != "TRANSFER MASUK BUNGA BULAN" {
		t.Errorf("description = %q", transaction.Description)
	}
	if transaction.CreditAmount != 1000000 || transaction.DebitAmount != 0 {
		t.Errorf("amounts = %+v", transaction)
	}
	if transaction.RunningBalance != 5000000 {
		t.Errorf("balance = %v", transaction.RunningBalance)
	}
	if got.OpeningBalance != 4000000 || got.ClosingBalance != 5000000 {
		t.Errorf("open/close = %v/%v", got.OpeningBalance, got.ClosingBalance)
	}
	if got.TotalCredit != 1 || got.TotalCreditAmount != 1000000 {
		t.Errorf("credit totals = %d/%v", got.TotalCredit, got.TotalCreditAmount)
	}
}

// Every continuation page reprints its header; the parser must not read those
// rows as transactions.
func TestResultSkipsRepeatedPageHeader(t *testing.T) {
	pages := samplePages()
	page4 := pdfdoc.Page{Page: 4, Rows: []pdfdoc.Row{
		row(120, word("REKENING", 100, 0), word("KORAN", 200, 0)),
		row(
			300,
			word("Tgl", 85, 0),
			word("Trx.", 120, 0),
			word("Valuta", 260, 0),
			word(
				"Uraian",
				425,
				0,
			),
			word("Debet", 1110, 0),
			word("Kredit", 1450, 0),
			word("Saldo", 1800, 0),
		),
		row(320,
			word("16/02", 85, 0), word("16/02", 260, 0), word("BIAYA", 425, 0),
			word("ADM", 600, 0), word("6.500,00", 1110, 0), word("4.993.500,00", 1800, 0),
		),
	}}
	pages = append(pages, page4)

	statement, err := Parser{}.Result(
		scanpipe.Text{Layout: &pdfdoc.Layout{Pages: pages, PageCount: 4}},
		scanpipe.Input{ID: "sha1", Filename: "permata.pdf", Size: 99},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)
	if got.TransactionCount != 2 {
		t.Fatalf("transactions = %d, want 2", got.TransactionCount)
	}
	second := got.Transactions[1]
	if second.DebitAmount != 6500 || second.RunningBalance != 4993500 {
		t.Errorf("second transaction = %+v", second)
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]float64{
		"22.832,00":    22832,
		"3.625.237,00": 3625237,
		"(1.000,00)":   -1000,
		"0,00":         0,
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
	for _, input := range []string{"", "TRANSFER"} {
		if _, err := parseAmount(input); err == nil {
			t.Errorf("parseAmount(%q) should fail", input)
		}
	}
}

func TestResultRequiresLayout(t *testing.T) {
	_, err := Parser{}.Result(scanpipe.Text{Body: "plain"}, scanpipe.Input{})
	if !errors.Is(err, ErrNoLayout) {
		t.Fatalf("err = %v, want ErrNoLayout", err)
	}
}

func TestValidatorFlagsBrokenBalance(t *testing.T) {
	statement := Statement{
		TransactionCount: 2,
		Transactions: []Transaction{
			{DebitAmount: 100, RunningBalance: 1000},
			{CreditAmount: 100, RunningBalance: 1200},
		},
		OpeningBalance:    900,
		ClosingBalance:    1200,
		TotalDebit:        1,
		TotalDebitAmount:  100,
		TotalCredit:       1,
		TotalCreditAmount: 100,
	}
	var found bool
	for _, issue := range (Validator{}).Validate(statement) {
		if issue.Field == "transactions[1].running_balance" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a running balance warning")
	}
}
