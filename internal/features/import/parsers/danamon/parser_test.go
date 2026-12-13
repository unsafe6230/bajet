package danamon

import (
	"testing"
	"time"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0 float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x0 + 40}
}

func span(text string, x0, x1 float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x1}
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
		row(word("RINCIAN TRANSAKSI", 15)),
		row(word("TABUNGAN", 15), word("DANAMON", 60)),
		row(word("TAB-123456", 15)),
		row(word("No.", 15), word("Nasabah", 35), word(":", 90), word("998877", 105)),
		row(word("Cabang", 15), word(":", 60), word("KCU", 75), word("JAKARTA", 105)),
		row(word("BUDI", 15), word("SANTOSO", 50)),
		row(word("Periode", 15), word(":", 60), word("1", 75), word("-", 85), word("31", 95),
			word("Januari", 110), word("2024", 155)),
		row(word("KETERANGAN", 80), word("DEBIT", 260), word("KREDIT", 350), word("SALDO", 445)),
		row(word("SALDO", 15), word("BULAN", 50), word("LALU", 90), word("1.000.000", 450)),
		row(word("02/01", 20), word("TRANSFER", 100), word("500.000", 300), word("500.000", 460)),
		row(word("MASUK", 100)),
		row(
			word("03/01", 20),
			word("BUNGA", 100),
			word("250.000,50", 400),
			word("750.000,50", 460),
		),
		row(word("TOTAL", 15), word("1.000.000", 300)),
	}}
	return &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}
}

func TestParseStatement(t *testing.T) {
	parser := Parser{Clock: clock.Fixed{T: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)}}
	result, err := parser.Result(
		scanpipe.Text{Pages: 1, Layout: statementLayout()},
		scanpipe.Input{ID: "abc", Size: 1024},
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.Product == nil || *statement.Info.Product != "TABUNGAN DANAMON" {
		t.Fatalf("product = %v", statement.Info.Product)
	}
	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "TAB-123456" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	if statement.Info.CustomerName == nil || *statement.Info.CustomerName != "BUDI SANTOSO" {
		t.Fatalf("customer = %v", statement.Info.CustomerName)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "1 - 31 Januari 2024" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}

	if statement.TransactionCount != 2 {
		t.Fatalf("transaction_count = %d, want 2", statement.TransactionCount)
	}
	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2024-01-02T00:00:00" {
		t.Fatalf("date = %v", first.TransactionDate)
	}
	if first.Description != "TRANSFER MASUK" {
		t.Fatalf("description = %q, want %q", first.Description, "TRANSFER MASUK")
	}
	if first.DebitAmount != 500000 {
		t.Fatalf("debit = %v", first.DebitAmount)
	}
	if first.RunningBalance != 500000 {
		t.Fatalf("balance = %v", first.RunningBalance)
	}

	second := statement.Transactions[1]
	if second.CreditAmount != 250000.50 {
		t.Fatalf("credit = %v", second.CreditAmount)
	}
	if statement.OpeningBalance != 1000000 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 750000.50 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalCredit != 1 || statement.TotalDebit != 1 {
		t.Fatalf("counts credit=%d debit=%d", statement.TotalCredit, statement.TotalDebit)
	}
	if statement.TotalDebitAmount != 500000 || statement.TotalCreditAmount != 250000.50 {
		t.Fatalf(
			"totals credit=%v debit=%v",
			statement.TotalCreditAmount,
			statement.TotalDebitAmount,
		)
	}
}

// The period label is what supplies the year for "02/01" style dates. Without
// it the legacy parser used the current year, and so does this port.
func TestYearFallsBackToClock(t *testing.T) {
	layout := &pdfdoc.Layout{Pages: []pdfdoc.Page{{Page: 1, Rows: []pdfdoc.Row{
		row(word("KETERANGAN", 80), word("DEBIT", 260), word("KREDIT", 350), word("SALDO", 445)),
		row(word("07/09", 20), word("BUNGA", 100), word("1.000", 400), word("1.000", 460)),
	}}}}
	parser := Parser{Clock: clock.Fixed{T: time.Date(2021, 1, 5, 0, 0, 0, 0, time.UTC)}}
	result, err := parser.Result(scanpipe.Text{Layout: layout}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)
	if got := *statement.Transactions[0].TransactionDate; got != "2021-09-07T00:00:00" {
		t.Fatalf("date = %q", got)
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
		"500.000":      500000,
		"0,00":         0,
	}
	for text, want := range cases {
		got, ok := parseAmount(text)
		if !ok || got != want {
			t.Fatalf("parseAmount(%q) = %v, %v; want %v", text, got, ok, want)
		}
	}
	if _, ok := parseAmount("-"); ok {
		t.Fatal("dash should not parse as an amount")
	}
}

func inquiryLayout() *pdfdoc.Layout {
	page := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(word("Transaction", 405), word("Inquiry", 493), word("Report", 545)),
		row(
			word("Account", 20),
			word("Number", 59),
			word(":", 110),
			word("003576088920", 117),
			word("Period", 634),
			word(":", 721),
			word("August", 824),
			word("01,", 858),
			word(
				"2026",
				875,
			),
			word("-", 900),
			word("August", 906),
			word("31,", 940),
			word("2026", 957),
		),
		row(word("Name", 20), word(":", 110), word("BPR", 117), word("SARASWATI", 140),
			word("EKABUM", 202), word("Print", 634), word("Date", 657), word(":", 721),
			word("September", 861), word("01,", 912), word("2026", 929), word("07:38", 954)),
		row(word("Currency", 20), word(":", 110), word("IDR", 117)),
		row(
			word("Opening", 634),
			word("Balance", 675),
			word(":", 721),
			word("1,008,423,400.22", 901),
		),
		row(word("Transaction", 165)),
		row(span("Posting", 23, 53), span("Date", 56, 75), span("Value", 102, 125),
			span("Date", 128, 147), span("Reference", 262, 304), span("Number", 306, 338),
			span("Description", 378, 423), span("Debit", 674, 695), span("Credit", 812, 836),
			span("Balance", 945, 977)),
		row(word("Branch", 165)),
		row(
			word("05", 23),
			word("Aug", 34),
			word("2026", 51),
			word("05", 102),
			word("Aug", 113),
			word(
				"2026",
				130,
			),
			word("9999", 165),
			word("2026080510222725962", 262),
			word("Putu", 378),
			word("Setiarini", 397),
			word("Juli", 428),
			span("0.00", 678, 694),
			span("500,000.00", 795, 835),
			span("1,008,923,400.22", 914, 976),
		),
		row(word("8794001201000037_BF_BMRIIDJA_HIASINT", 378)),
		row(word("27", 23), word("Aug", 34), word("2026", 51), word("27", 102), word("Aug", 113),
			word("2026", 130), word("310", 165), word("71102026082700210013", 262),
			span("5,000,000,000.00", 632, 694), span("0.00", 819, 835),
			span("1,399,449,400.22", 914, 976)),
		row(word("Total", 378), span("7,000,275,000.00", 632, 694),
			span("7,398,293,627.17", 773, 835), span("1,406,442,027.39", 914, 976)),
	}}
	return &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1}
}

func TestParseInquiryStatement(t *testing.T) {
	parser := Parser{Clock: clock.Fixed{T: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)}}
	result, err := parser.Result(scanpipe.Text{Layout: inquiryLayout()}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)

	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "003576088920" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	if statement.Info.CustomerName == nil ||
		*statement.Info.CustomerName != "BPR SARASWATI EKABUM" {
		t.Fatalf("customer = %v", statement.Info.CustomerName)
	}
	if statement.Info.Periode == nil ||
		*statement.Info.Periode != "August 01, 2026 - August 31, 2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}
	if statement.Info.Product != nil {
		t.Fatalf("product = %v, want nil", statement.Info.Product)
	}

	if statement.TransactionCount != 2 {
		t.Fatalf("transaction_count = %d, want 2", statement.TransactionCount)
	}
	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-08-05T00:00:00" {
		t.Fatalf("date = %v", first.TransactionDate)
	}
	if first.ValueDate == nil || *first.ValueDate != "2026-08-05T00:00:00" {
		t.Fatalf("value date = %v", first.ValueDate)
	}
	if first.Description != "Putu Setiarini Juli 8794001201000037_BF_BMRIIDJA_HIASINT" {
		t.Fatalf("description = %q", first.Description)
	}
	if first.DebitAmount != 0 || first.CreditAmount != 500000 {
		t.Fatalf("amounts debit=%v credit=%v", first.DebitAmount, first.CreditAmount)
	}
	if first.RunningBalance != 1008923400.22 {
		t.Fatalf("balance = %v", first.RunningBalance)
	}

	second := statement.Transactions[1]
	if second.DebitAmount != 5000000000 || second.CreditAmount != 0 {
		t.Fatalf("amounts debit=%v credit=%v", second.DebitAmount, second.CreditAmount)
	}

	if statement.OpeningBalance != 1008423400.22 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 1399449400.22 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalCredit != 1 || statement.TotalDebit != 1 {
		t.Fatalf("counts credit=%d debit=%d", statement.TotalCredit, statement.TotalDebit)
	}
	if statement.TotalDebitAmount != 5000000000 || statement.TotalCreditAmount != 500000 {
		t.Fatalf(
			"totals credit=%v debit=%v",
			statement.TotalCreditAmount,
			statement.TotalDebitAmount,
		)
	}
}

func withTop(r pdfdoc.Row, top float64) pdfdoc.Row {
	for index := range r.Words {
		r.Words[index].Top = top
		r.Words[index].Bottom = top + 10
	}
	return r
}

// The inquiry form centres a wrapped description on its row, so part of the
// text is extracted above and part below. Both halves belong to the row
// between them, not to the previous transaction.
func TestInquiryDescriptionWrapsAroundItsRow(t *testing.T) {
	header := withTop(row(span("Posting", 23, 53), span("Date", 56, 75), span("Value", 102, 125),
		span("Date", 128, 147), span("Reference", 262, 304), span("Number", 306, 338),
		span("Description", 378, 423), span("Debit", 674, 695), span("Credit", 812, 836),
		span("Balance", 945, 977)), 100)
	transaction := func(day string, top, credit float64, inline string) pdfdoc.Row {
		words := []pdfdoc.Word{
			span(day, 23, 32), span("Aug", 34, 48), span("2026", 51, 68),
			span(day, 102, 111), span("Aug", 113, 127), span("2026", 130, 147),
			span("9999", 165, 183), span("2026080510222725962", 262, 347),
			span("0.00", 678, 694), span(creditText(credit), 795, 835),
			span("1,000,000.00", 914, 976),
		}
		if inline != "" {
			words = append(
				words[:7],
				append([]pdfdoc.Word{span(inline, 378, 420)}, words[7:]...)...)
		}
		return withTop(pdfdoc.Row{Words: words}, top)
	}
	layout := &pdfdoc.Layout{Pages: []pdfdoc.Page{{Page: 1, Rows: []pdfdoc.Row{
		header,
		withTop(row(span("PREFIX1", 378, 430)), 195),
		transaction("05", 200, 1, "Alpha"),
		withTop(row(span("SUFFIX1", 378, 430)), 205),
		withTop(row(span("PREFIX2", 378, 430)), 225),
		transaction("06", 230, 2, "Beta"),
		withTop(row(span("SUFFIX2", 378, 430)), 235),
	}}}}

	result, err := Parser{Clock: clock.Fixed{T: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)}}.
		Result(scanpipe.Text{Layout: layout}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	statement := result.(Statement)
	if statement.TransactionCount != 2 {
		t.Fatalf("transaction_count = %d, want 2", statement.TransactionCount)
	}
	if got := statement.Transactions[0].Description; got != "PREFIX1 Alpha SUFFIX1" {
		t.Fatalf("description = %q", got)
	}
	if got := statement.Transactions[1].Description; got != "PREFIX2 Beta SUFFIX2" {
		t.Fatalf("description = %q", got)
	}
}

func creditText(value float64) string {
	if value == 1 {
		return "500,000.00"
	}
	return "750,000.00"
}
