package bca

import (
	"errors"
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x0 + 20, Top: top, Bottom: top + 8}
}

func row(top float64, words ...pdfdoc.Word) pdfdoc.Row {
	content := ""
	for index, w := range words {
		if index > 0 {
			content += " "
		}
		content += w.Text
	}
	return pdfdoc.Row{Content: content, Words: words}
}

// statement is a two-transaction page: a credit and a debit, both with a
// running balance and an amount column that decide the direction.
func statement() pdfdoc.Page {
	return pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(
			60,
			word(
				"PERIODE",
				25,
				60,
			),
			word(":", 60, 60),
			word("AGUSTUS", 70, 60),
			word("2026", 120, 60),
		),
		row(70, word("REKENING", 25, 70), word(":", 70, 70), word("1234567890", 80, 70)),
		row(120, word("ANAK", 30, 120), word("AGUNG", 60, 120)),
		row(130, word("JL", 30, 130), word("KARANGDUREN", 50, 130)),
		row(400,
			word("TANGGAL", 30, 400), word("KETERANGAN", 90, 400), word("CBG", 200, 400),
			word("MUTASI", 380, 400), word("SALDO", 510, 400),
		),
		row(420,
			word("01/08", 31, 420), word("TRSF", 85, 420), word("E-BANKING", 95, 420),
			word("1,000.00", 380, 420), word("CR", 450, 420), word("5,000.00", 505, 420),
		),
		row(440,
			word("02/08", 31, 440), word("BIAYA", 85, 440), word("ADM", 95, 440),
			word("6,500.00", 380, 440), word("DB", 450, 440), word("4,993.50", 505, 440),
		),
	}}
}

func parsePage(t *testing.T, page pdfdoc.Page) Statement {
	t.Helper()
	result, err := Parser{}.Result(scanpipe.Text{
		Body:   "stmt",
		Pages:  1,
		Layout: &pdfdoc.Layout{Pages: []pdfdoc.Page{page}, PageCount: 1},
	}, scanpipe.Input{ID: "abc", Filename: "bca.pdf", Size: 1024})
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	statement, ok := result.(Statement)
	if !ok {
		t.Fatalf("Result returned %T", result)
	}
	return statement
}

func TestParserReadsHeaderAndTransactions(t *testing.T) {
	statement := parsePage(t, statement())

	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "1234567890" {
		t.Fatalf("account number = %v", statement.Info.AccountNumber)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "AGUSTUS 2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	// The legacy header block puts everything after the first name word into the
	// address, so the customer name is one token here. That is the behaviour we
	// are reproducing, not a target.
	if statement.Info.CustomerName == nil || *statement.Info.CustomerName != "ANAK" {
		t.Fatalf("customer name = %v", statement.Info.CustomerName)
	}
	if statement.Info.CustomerAddress == nil ||
		*statement.Info.CustomerAddress != "AGUNG JL KARANGDUREN" {
		t.Fatalf("customer address = %v", statement.Info.CustomerAddress)
	}

	if statement.TransactionCount != 2 {
		t.Fatalf("transactions = %d, want 2", statement.TransactionCount)
	}
	credit := statement.Transactions[0]
	if !credit.IsCredit || credit.Amount != 1000 || credit.RunningBalance != 5000 {
		t.Fatalf("credit = %+v", credit)
	}
	if credit.TransactionDate != "2026-08-01T00:00:00" {
		t.Fatalf("credit date = %v", credit.TransactionDate)
	}
	if credit.DescriptionLine1 != "TRSF\nE-BANKING" {
		t.Fatalf("description = %q", credit.DescriptionLine1)
	}

	debit := statement.Transactions[1]
	if debit.IsCredit || debit.Amount != 6500 || debit.RunningBalance != 4993.5 {
		t.Fatalf("debit = %+v", debit)
	}

	if statement.TotalCredit != 1 || statement.TotalDebit != 1 {
		t.Fatalf("totals credit=%d debit=%d", statement.TotalCredit, statement.TotalDebit)
	}
	if statement.TotalCreditAmount != 1000 || statement.TotalDebitAmount != 6500 {
		t.Fatalf(
			"total amounts credit=%v debit=%v",
			statement.TotalCreditAmount,
			statement.TotalDebitAmount,
		)
	}
	if statement.PDFMetadata == nil || statement.PDFMetadata.FileHashSHA1 == nil ||
		*statement.PDFMetadata.FileHashSHA1 != "abc" {
		t.Fatalf("metadata = %+v", statement.PDFMetadata)
	}
}

func TestParserStopsAtSummaryFooter(t *testing.T) {
	page := statement()
	page.Rows = append(page.Rows,
		row(460, word("SALDO", 90, 460), word("AWAL", 130, 460), word("4,000.00", 505, 460)),
		row(480, word("03/08", 31, 480), word("SHOULD", 85, 480), word("NOT", 95, 480)),
	)
	parsed := parsePage(t, page)
	if parsed.TransactionCount != 2 {
		t.Fatalf(
			"transactions = %d, want 2: rows after the footer must be ignored",
			parsed.TransactionCount,
		)
	}
}

func TestParserKeepsPendDate(t *testing.T) {
	page := statement()
	page.Rows = append(page.Rows, row(
		460,
		word(
			"PEND",
			31,
			460,
		),
		word("TRSF", 85, 460),
		word("50,000.00", 380, 460),
		word("DB", 450, 460),
		word("4,943.50", 505, 460),
	))
	parsed := parsePage(t, page)
	last := parsed.Transactions[parsed.TransactionCount-1]
	if last.TransactionDate != "PEND" {
		t.Fatalf("date = %v, want PEND", last.TransactionDate)
	}
	if last.IsCredit {
		t.Fatalf("PEND row should be debit: %+v", last)
	}
}

func TestResultRejectsPlainText(t *testing.T) {
	if _, err := (Parser{}).Result(
		scanpipe.Text{Body: "no layout"},
		scanpipe.Input{},
	); !errors.Is(
		err,
		ErrNoLayout,
	) {
		t.Fatalf("err = %v, want ErrNoLayout", err)
	}
}

func TestValidatorFlagsMissingHeader(t *testing.T) {
	statement := parsePage(t, pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(60, word("TANGGAL", 30, 60), word("KETERANGAN", 90, 60), word("CBG", 200, 60),
			word("MUTASI", 380, 60), word("SALDO", 510, 60)),
	}})
	issues := Validator{}.Validate(statement)
	if len(issues) == 0 {
		t.Fatal("expected issues for a statement with no header fields and no transactions")
	}
	var hasEmpty bool
	for _, issue := range issues {
		if issue.Code == "empty" {
			hasEmpty = true
		}
	}
	if !hasEmpty {
		t.Fatalf("expected an empty-transactions issue, got %+v", issues)
	}
}

func TestParseAmount(t *testing.T) {
	cases := map[string]float64{
		"1,234,567.89": 1234567.89,
		"(500.00)":     -500,
		"-250.50":      -250.5,
		"0.00":         0,
	}
	for input, want := range cases {
		got, err := parseAmount(input)
		if err != nil {
			t.Fatalf("parseAmount(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("parseAmount(%q) = %v, want %v", input, got, want)
		}
	}
	if _, err := parseAmount("CR"); err == nil {
		t.Fatal("expected an error for a non-numeric cell")
	}
}
