package kanti

import (
	"strings"
	"testing"

	"bajet/internal/platform/scanpipe"
)

const sampleBody = `BPR KANTI
JL. RAYA DENPASAR NO 1
NOMOR REKENING : 123-456-789
BUDI SANTOSO
JL. MELATI 5
PERIODE : 01-01-2026 s/d 31-01-2026
TANGGAL CETAK : 05-02-2026
PLAFOND : 25,000,000.00
+----+--------+----------+------+----+------------+-------------+
| Tanggal Posting | Valuta | U r a i a n | Kode | D/K | Jumlah | Saldo |
| 05-01-2026 | 05-01-2026 | SETORAN TUNAI | ST | K | 1,000,000.00 | 2,000,000.00 |
| 03-01-2026 | 03-01-2026 | TARIK TUNAI | TT | D | 500,000.00 | 1,000,000.00 |
|  |  | SALDO AWAL |  |  |  | 1,500,000.00 |
|  |  | SALDO AKHIR |  |  |  | 2,000,000.00 |
`

func TestParseStatement(t *testing.T) {
	result, err := (Parser{}).Result(scanpipe.Text{Body: sampleBody, Pages: 1}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "123-456-789" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	// Legacy quirk, ported as is: the first uppercase line of at most six
	// words wins, and on these statements that is the bank's own header, so
	// customer_name is "BPR KANTI" and the real name lands in the address.
	if statement.Info.CustomerName == nil || *statement.Info.CustomerName != "BPR KANTI" {
		t.Fatalf("customer = %v", statement.Info.CustomerName)
	}
	if statement.Info.CustomerAddress == nil ||
		!strings.Contains(*statement.Info.CustomerAddress, "JL. MELATI 5") {
		t.Fatalf("address = %v", statement.Info.CustomerAddress)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "01-01-2026 s/d 31-01-2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.ReportDate == nil || *statement.Info.ReportDate != "2026-02-05T00:00:00" {
		t.Fatalf("report date = %v", statement.Info.ReportDate)
	}
	if statement.Info.Plafond == nil || *statement.Info.Plafond != 25000000 {
		t.Fatalf("plafond = %v", statement.Info.Plafond)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}
	if statement.PDFMetadata == nil || statement.PDFMetadata.PageCount == nil ||
		*statement.PDFMetadata.PageCount != 1 {
		t.Fatalf("page_count = %v", statement.PDFMetadata)
	}

	// Rows are sorted by posting date, so the debit of 03-01 comes first.
	if statement.TransactionCount != 2 {
		t.Fatalf("count = %d, want 2", statement.TransactionCount)
	}
	first := statement.Transactions[0]
	if first.PostingDate == nil || *first.PostingDate != "2026-01-03T00:00:00" {
		t.Fatalf("first date = %v", first.PostingDate)
	}
	if first.IsCredit || first.Amount != 500000 || first.RunningBalance != 1000000 {
		t.Fatalf("first = %+v", first)
	}

	// Opening balance reverses the first transaction: balance + debit.
	if statement.OpeningBalance != 1500000 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 2000000 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalCredit != 1 || statement.TotalDebit != 1 {
		t.Fatalf("counts credit=%d debit=%d", statement.TotalCredit, statement.TotalDebit)
	}
	if statement.TotalCreditAmount != 1000000 || statement.TotalDebitAmount != 500000 {
		t.Fatalf(
			"totals credit=%v debit=%v",
			statement.TotalCreditAmount,
			statement.TotalDebitAmount,
		)
	}
}

func TestResultNeedsText(t *testing.T) {
	if _, err := (Parser{}).Result(scanpipe.Text{}, scanpipe.Input{}); err != errNoText {
		t.Fatalf("err = %v, want errNoText", err)
	}
}

func TestParseAmountPlaceholders(t *testing.T) {
	for _, placeholder := range []string{"", ",00", ".00", "-"} {
		if _, ok := parseAmount(placeholder); ok {
			t.Fatalf("%q should be absent, not zero", placeholder)
		}
	}
	if value, ok := parseAmount("25,257,238.92"); !ok || value != 25257238.92 {
		t.Fatalf("got %v, %v", value, ok)
	}
}

// The statement prints single-digit days ("5-02-2026"); Python's %d accepts
// them, and so a two-digit-only layout silently drops every date. Without a
// date the rows are not reordered and the closing balance is the last PDF row
// rather than the last transaction.
func TestParseUnpaddedDates(t *testing.T) {
	const body = `BPR KANTI
NOMOR REKENING : 0010223504
PERIODE : MAI - 2026
TANGGAL CETAK : 5-05-2026
| 14-02-2026 | 14-02-2026 | BUNGA | 1101 | K | 10.00 | 130.00 |
| 5-02-2026 | 5-02-2026 | BUNGA | 1101 | K | 20.00 | 120.00 |
`

	result, err := (Parser{}).Result(scanpipe.Text{Body: body, Pages: 1}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.ReportDate == nil || *statement.Info.ReportDate != "2026-05-05T00:00:00" {
		t.Fatalf("report date = %v", statement.Info.ReportDate)
	}
	if statement.TransactionCount != 2 {
		t.Fatalf("count = %d, want 2", statement.TransactionCount)
	}
	first := statement.Transactions[0]
	if first.PostingDate == nil || *first.PostingDate != "2026-02-05T00:00:00" {
		t.Fatalf("first date = %v, want the sorted first row", first.PostingDate)
	}
	if first.ValutaDate == nil || *first.ValutaDate != "2026-02-05T00:00:00" {
		t.Fatalf("valuta date = %v", first.ValutaDate)
	}
	if statement.ClosingBalance != 130 {
		t.Fatalf("closing = %v, want the balance of the last transaction", statement.ClosingBalance)
	}
}
