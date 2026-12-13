package maybank

import (
	"strings"
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0, x1, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x1, Top: top, Bottom: top + 10}
}

func row(words ...pdfdoc.Word) pdfdoc.Row {
	content := ""
	for index, value := range words {
		if index > 0 {
			content += " "
		}
		content += value.Text
	}
	return pdfdoc.Row{Content: content, Words: words}
}

// dateRow is one printed transaction line: the date, optional inline
// description, and the three right-aligned amounts.
func dateRow(date string, top float64, inline string, debit, credit, balance string) pdfdoc.Row {
	words := []pdfdoc.Word{word(date, 23, 73, top)}
	if inline != "" {
		words = append(words, word(inline, 99, 160, top))
	}
	return row(append(words,
		word(debit, 254, 315, top),
		word(credit, 383, 431, top),
		word(balance, 516, 573, top),
	)...)
}

func statementLayout() *pdfdoc.Layout {
	first := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(word("I", 16, 18.78, 79.6), word("KADEK", 22.03, 51.37, 79.6),
			word("DWI", 54.62, 72.28, 79.6), word("TAMASUTA", 75.53, 124, 79.6)),
		row(word("BR", 16, 27.48, 92.6), word("GERIH", 30.5, 57.77, 92.6),
			word("BATUAN", 60.79, 96.9, 92.6), word("RT.", 99.93, 115.23, 92.6),
			word("111/RW.", 118.25, 157.25, 92.6), word("111", 160.27, 176, 92.6)),
		row(word("Periode", 368, 402.67, 103.6), word("Laporan:", 405.87, 446, 103.6),
			word("1-31/08/2026", 522, 581, 103.6)),
		row(word("Bali", 16, 32.06, 118.6), word("80582", 34.64, 60, 118.6),
			word("No", 414, 425.67, 118.6), word("CIF:", 428.54, 446, 118.6),
			word("G306823790", 529, 581, 118.6)),
	}}

	second := pdfdoc.Page{Page: 2, Rows: []pdfdoc.Row{
		row(word("DETAIL", 203, 250, 70.64), word("&", 254, 263.88, 70.64),
			word("MUTASI", 268.14, 316.6, 70.64), word("TRANSAKSI", 320.85, 392, 70.64)),
		row(word("Nama", 16, 42.38, 146.1), word("Produk/Mata", 45.7, 106.2, 146.1),
			word("Uang", 109.52, 133, 146.1), word("Maybank", 158, 198.87, 146.1),
			word("Tabungan/", 201.97, 251.51, 146.1), word("IDR", 254.61, 270, 146.1)),
		row(word("Nomor", 16, 48.16, 162.1), word("Rekening", 51.83, 97, 162.1),
			word("1195021005", 158, 218, 162.1)),
		row(word("IDR", 444, 461.22, 137.07)),
		row(word("Tanggal", 23, 60, 207.6)),
		row(word("Keterangan", 99, 154, 214.1), word("Mutasi", 219, 249.13, 214.1),
			word("Debet", 252.23, 280.08, 214.1), word("(IDR)", 283.18, 306, 214.1),
			word("Mutasi", 330, 360.33, 214.1), word("Kredit", 363.51, 392.85, 214.1),
			word("(IDR)", 396.02, 419, 214.1), word("Saldo", 446, 471.03, 214.1),
			word("(IDR)", 474.15, 497, 214.1)),
		row(word("Transaksi", 23, 67, 220.6)),
		row(word("Saldo", 99, 121.83, 271.6), word("Awal", 124.3, 145, 271.6),
			word("100.000,00", 516, 573.41, 271.6)),
		row(word("BRINIDJA010O02100606", 99, 202, 311.1)),
		dateRow("01/08/2026", 317.6, "", "0,00", "50.000,00", "150.000,00"),
		row(word("85CITRA", 99, 136.12, 324.1), word("SA", 139, 150, 324.1)),
		dateRow("01/08/2026", 363.6, "I GST AYU /", "0,00", "300.000,00", "450.000,00"),
		row(word("TRF", 99, 115.83, 403.1), word("KE", 118, 129, 403.1),
			word("002", 132, 148, 403.1), word("HARBRI", 151, 194, 403.1)),
		dateRow("01/08/2026", 409.6, "", "-75.000,00", "0,00", "375.000,00"),
		row(word("RUDI", 99, 120.18, 416.1), word("HARTONO", 123, 175, 416.1)),
		row(word("Total", 23, 47, 423.1), word("-75.000,00", 239, 315, 423.1),
			word("350.000,00", 359, 431, 423.1)),
		row(word("375.000,00", 517, 573.36, 458.1)),
		row(word("HALAMAN", 524, 554.24, 827.82), word(":", 558.62, 561.19, 827.82),
			word("2", 565.57, 569.23, 827.82), word("/", 571.45, 575.12, 827.82),
			word("3", 577.33, 581, 827.82)),
	}}

	return &pdfdoc.Layout{Pages: []pdfdoc.Page{first, second}, PageCount: 2}
}

func TestParseStatement(t *testing.T) {
	result, err := (Parser{}).Result(
		scanpipe.Text{Pages: 2, Layout: statementLayout()},
		scanpipe.Input{ID: "abc", Size: 1024},
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.Product == nil || *statement.Info.Product != "Maybank Tabungan" {
		t.Fatalf("product = %v", statement.Info.Product)
	}
	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "1195021005" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	if statement.Info.CustomerName == nil ||
		*statement.Info.CustomerName != "I KADEK DWI TAMASUTA" {
		t.Fatalf("customer = %v", statement.Info.CustomerName)
	}
	if statement.Info.CIF == nil || *statement.Info.CIF != "G306823790" {
		t.Fatalf("cif = %v", statement.Info.CIF)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "1-31/08/2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}

	if statement.TransactionCount != 3 {
		t.Fatalf("transaction_count = %d, want 3", statement.TransactionCount)
	}
	if statement.OpeningBalance != 100000 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 375000 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalDebitAmount != 75000 || statement.TotalCreditAmount != 350000 {
		t.Fatalf(
			"totals debit=%v credit=%v",
			statement.TotalDebitAmount,
			statement.TotalCreditAmount,
		)
	}
	if statement.TotalDebit != 1 || statement.TotalCredit != 2 {
		t.Fatalf("counts debit=%d credit=%d", statement.TotalDebit, statement.TotalCredit)
	}

	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-08-01T00:00:00" {
		t.Fatalf("date = %v", first.TransactionDate)
	}
	// The reference line is printed above the dated row and the counterparty
	// below it; both belong to the same transaction, in printed order.
	if first.Description != "BRINIDJA010O02100606\n85CITRA SA" {
		t.Fatalf("first description = %q", first.Description)
	}
	if first.CreditAmount != 50000 || first.RunningBalance != 150000 {
		t.Fatalf("first credit = %v balance = %v", first.CreditAmount, first.RunningBalance)
	}

	if got := statement.Transactions[1].Description; got != "I GST AYU /" {
		t.Fatalf("second description = %q", got)
	}
	third := statement.Transactions[2]
	if third.Description != "TRF KE 002 HARBRI\nRUDI HARTONO" {
		t.Fatalf("third description = %q", third.Description)
	}
	if third.DebitAmount != 75000 || third.CreditAmount != 0 {
		t.Fatalf("third debit = %v credit = %v", third.DebitAmount, third.CreditAmount)
	}
}

// The page header is reprinted on every transaction page; it must not become a
// description of the first transaction below it.
func TestHeaderRowsAreNotDescriptions(t *testing.T) {
	layout := statementLayout()
	result, err := (Parser{}).Result(scanpipe.Text{Layout: layout}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, transaction := range result.(Statement).Transactions {
		for _, noise := range []string{"Keterangan", "HALAMAN", "Tanggal", "Transaksi"} {
			if strings.Contains(transaction.Description, noise) {
				t.Fatalf("description %q contains header %q", transaction.Description, noise)
			}
		}
	}
}

func TestResultNeedsLayout(t *testing.T) {
	if _, err := (Parser{}).Result(
		scanpipe.Text{Body: "plain"},
		scanpipe.Input{},
	); err != ErrNoLayout {
		t.Fatalf("err = %v, want ErrNoLayout", err)
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]float64{
		"1.500.000,50": 1500000.50,
		"-75.000,00":   -75000,
		"0,00":         0,
		"183,00":       183,
	}
	for text, want := range cases {
		got, ok := parseAmount(text)
		if !ok || got != want {
			t.Fatalf("parseAmount(%q) = %v, %v; want %v", text, got, ok, want)
		}
	}
}
