package cimb

import (
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0 float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x0 + 45}
}

func row(words ...pdfdoc.Word) pdfdoc.Row {
	content := ""
	for i, value := range words {
		if i > 0 {
			content += " "
		}
		content += value.Text
	}
	return pdfdoc.Row{Content: content, Words: words}
}

func statementLayout() *pdfdoc.Layout {
	page := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(
			word("Jenis", 15),
			word("Produk", 50),
			word(":", 100),
			word("CIMB", 115),
			word("Niaga", 160),
		),
		row(word("No.", 15), word("Rekening", 40), word(":", 110), word("1234567890", 125)),
		row(word("Nama", 15), word(":", 60), word("BUDI", 75), word("SANTOSO", 110)),
		row(word("Mata", 15), word("Uang", 50), word(":", 95), word("IDR", 110)),
		row(
			word("Periode", 15),
			word(":", 70),
			word("01", 85),
			word("JAN", 105),
			word("2026", 140),
		),
		row(
			word("TANGGAL", 20),
			word("KETERANGAN", 95),
			word("DEBET", 300),
			word("KREDIT", 395),
			word("SALDO", 490),
		),
		row(
			word("03/01/2026", 20),
			word("TRANSFER", 100),
			word("1,000.00", 300),
			word("9,000.00", 490),
		),
		row(word("KE", 100), word("REKANAN", 125)),
		row(word("04/01/2026", 20), word("BUNGA", 100), word("500.00", 395), word("9,500.00", 490)),
		row(word("Saldo", 20), word("Awal", 60), word("IDR", 300), word("10,000.00", 340)),
		row(word("Total", 20), word("Kredit", 60), word("IDR", 300), word("500.00", 340)),
		row(word("Total", 20), word("Debit", 60), word("IDR", 300), word("1,000.00", 340)),
		row(word("Saldo", 20), word("Akhir", 60), word("IDR", 300), word("9,500.00", 340)),
	}}
	return &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}
}

func TestParseStatement(t *testing.T) {
	result, err := (Parser{}).Result(scanpipe.Text{Layout: statementLayout()}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.Product == nil || *statement.Info.Product != "CIMB Niaga" {
		t.Fatalf("product = %v", statement.Info.Product)
	}
	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "1234567890" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "01 JAN 2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}

	if statement.TransactionCount != 2 {
		t.Fatalf("count = %d, want 2", statement.TransactionCount)
	}
	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-01-03T00:00:00" {
		t.Fatalf("date = %v", first.TransactionDate)
	}
	if first.Description != "TRANSFER\nKE\nREKANAN" {
		t.Fatalf("description = %q", first.Description)
	}
	if first.DebitAmount != 1000 || first.RunningBalance != 9000 {
		t.Fatalf("debit = %v balance = %v", first.DebitAmount, first.RunningBalance)
	}

	// The printed footer overrides the arithmetic.
	if statement.OpeningBalance != 10000 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 9500 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalDebitAmount != 1000 || statement.TotalCreditAmount != 500 {
		t.Fatalf(
			"totals credit=%v debit=%v",
			statement.TotalCreditAmount,
			statement.TotalDebitAmount,
		)
	}
	if statement.TotalCredit != 1 || statement.TotalDebit != 1 {
		t.Fatalf("counts credit=%d debit=%d", statement.TotalCredit, statement.TotalDebit)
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
	if value, ok := parseAmount("119,769,841.91"); !ok || value != 119769841.91 {
		t.Fatalf("got %v, %v", value, ok)
	}
	if _, ok := parseAmount("SALDO"); ok {
		t.Fatal("text should not parse as an amount")
	}
}
