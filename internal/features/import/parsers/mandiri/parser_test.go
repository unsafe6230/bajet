package mandiri

import (
	"strings"
	"testing"
	"time"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

// word places one word at a column. Only X0 is read by the parsers; the right
// edge is filled so the value looks like a real word.
func word(text string, x0, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x0 + 12, Top: top, Bottom: top + 8}
}

// row builds a row whose content is the words joined, which is what the header
// and noise checks read.
func row(top float64, words ...pdfdoc.Word) pdfdoc.Row {
	parts := make([]string, 0, len(words))
	for _, w := range words {
		parts = append(parts, w.Text)
	}
	return pdfdoc.Row{Content: strings.Join(parts, " "), Words: words}
}

func layout(pages ...pdfdoc.Page) scanpipe.Text {
	return scanpipe.Text{Layout: &pdfdoc.Layout{
		Pages:     pages,
		PageCount: len(pages),
		Meta:      &pdfdoc.Meta{PageCount: len(pages), PDFVersion: "1.5"},
	}}
}

var input = scanpipe.Input{ID: "abc123", Filename: "statement.pdf", Size: 61555}

func TestClassifyPicksTemplateFromPageOne(t *testing.T) {
	cases := map[TemplateType]string{
		TemplateKopra:        "Account Statement\nKopra by Mandiri\nAccount No. 1300000099187",
		TemplateEStatement:   "e-Statement\nMenara Mandiri\nNama/Name : X",
		TemplateConsolidated: "Rekening Koran\nStatement of Account\nRingkasan",
		TemplateUnknown:      "something else entirely",
	}
	for want, page := range cases {
		if got := classify(page); got != want {
			t.Errorf("classify(%q) = %q, want %q", page, got, want)
		}
	}
}

func TestResultRejectsPlainTextAndUnknownTemplates(t *testing.T) {
	if _, err := (Parser{}).Result(scanpipe.Text{Body: "no layout"}, input); err != ErrNoLayout {
		t.Errorf("plain text: got %v, want ErrNoLayout", err)
	}
	unknown := layout(pdfdoc.Page{Rows: []pdfdoc.Row{row(20, word("hello", 10, 20))}})
	if _, err := (Parser{}).Result(unknown, input); err != ErrUnknownTemplate {
		t.Errorf("unknown template: got %v, want ErrUnknownTemplate", err)
	}
}

func TestKopraReadsOneAmountPerRow(t *testing.T) {
	page := pdfdoc.Page{Rows: []pdfdoc.Row{
		row(1, word("Account", 10, 1), word("Statement", 60, 1)),
		row(3, word("Kopra", 10, 3), word("by", 50, 3), word("Mandiri", 70, 3)),
		row(5, word("Account", 10, 5), word("No.", 60, 5)),
		row(20, word("1300000099187", 20, 20), word("DIGITAL", 210, 20), word("AMORE", 270, 20)),
		row(35, word("Period", 10, 35), word("Currency", 60, 35), word("Branch", 120, 35)),
		row(50, word("01", 100, 50), word("Jan", 120, 50), word("2026", 140, 50),
			word("-", 170, 50), word("31", 190, 50), word("Jan", 210, 50), word("2026", 230, 50),
			word("IDR", 260, 50), word("KCP", 300, 50), word("TEST", 340, 50)),
		row(70, word("Posting", 10, 70), word("Date", 60, 70), word("Remark", 115, 70)),
		row(90, word("05", 40, 90), word("Jan", 50, 90), word("2026", 60, 90)),
		row(100, word("10:20:30", 40, 100)),
		row(110, word("TRANSFER", 120, 110), word("KELUAR", 180, 110)),
		row(120, word("1,000,000.00", 330, 120), word("5,000,000.00", 510, 120)),
	}}

	statement, err := (Parser{Clock: clock.Wall()}).Result(layout(page), input)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "1300000099187" {
		t.Errorf("account number = %v", got.Info.AccountNumber)
	}
	if got.Info.CustomerName == nil || *got.Info.CustomerName != "DIGITAL AMORE" {
		t.Errorf("customer name = %v", got.Info.CustomerName)
	}
	if got.Info.Periode == nil || *got.Info.Periode != "01 Jan 2026 - 31 Jan 2026" {
		t.Errorf("periode = %v", got.Info.Periode)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Errorf("currency = %v", got.Info.Currency)
	}
	if got.Info.Branch == nil || *got.Info.Branch != "KCP TEST" {
		t.Errorf("branch = %v", got.Info.Branch)
	}
	if got.TransactionCount != 1 {
		t.Fatalf("transactions = %d, want 1", got.TransactionCount)
	}
	transaction := got.Transactions[0]
	if transaction.TransactionDate == nil || *transaction.TransactionDate != "2026-01-05T00:00:00" {
		t.Errorf("date = %v", transaction.TransactionDate)
	}
	if transaction.IsCredit || transaction.Amount != 1000000 ||
		transaction.RunningBalance != 5000000 {
		t.Errorf("amount = %+v", transaction)
	}
	if transaction.Description != "TRANSFER KELUAR" {
		t.Errorf("description = %q", transaction.Description)
	}
	// Opening is derived from the first transaction, not printed.
	if got.OpeningBalance != 6000000 {
		t.Errorf("opening balance = %v, want 6000000", got.OpeningBalance)
	}
	if got.TotalDebit != 1 || got.TotalDebitAmount != 1000000 || got.TotalCredit != 0 {
		t.Errorf("totals = %+v", got)
	}
	if got.PDFMetadata == nil || got.PDFMetadata.TemplateType == nil ||
		*got.PDFMetadata.TemplateType != "kopra" {
		t.Errorf("template type = %+v", got.PDFMetadata)
	}
}

func TestEStatementUsesTheSignForDirection(t *testing.T) {
	page := pdfdoc.Page{Rows: []pdfdoc.Row{
		row(5, word("e-Statement", 10, 5), word("Menara", 80, 5), word("Mandiri", 120, 5)),
		row(15, word("Nama/Name", 10, 15), word(":", 80, 15), word("BUDI", 90, 15),
			word("Periode/Period", 150, 15), word(":", 240, 15), word("01", 250, 15),
			word("May", 265, 15), word("2026", 285, 15), word("-", 310, 15),
			word("31", 320, 15), word("May", 335, 15), word("2026", 355, 15),
			word("1", 400, 15), word("of", 405, 15), word("2", 415, 15)),
		row(25, word("Cabang/Branch", 10, 25), word(":", 95, 25), word("KCP", 105, 25),
			word("TEST", 130, 25), word("Dicetak", 165, 25)),
		row(35, word("Mata Uang/Currency", 10, 35), word(":", 130, 35), word("IDR", 140, 35)),
		row(45, word("1450011162753", 10, 45)),
		row(60, word("No", 10, 60), word("Tanggal", 50, 60), word("Keterangan", 115, 60),
			word("Nominal", 365, 60), word("Saldo", 510, 60)),
		row(80, word("01", 50, 80), word("May", 65, 80), word("2026", 90, 80)),
		row(90, word("TRANSFER", 115, 90), word("MASUK", 175, 90)),
		row(100, word("10:20:30", 50, 100)),
		row(110, word("+1.000.000,00", 370, 110), word("3.000.000,00", 510, 110)),
		row(130, word("02", 50, 130), word("May", 65, 130), word("2026", 90, 130)),
		row(140, word("TARIK", 115, 140), word("TUNAI", 155, 140)),
		row(150, word("11:00:00", 50, 150)),
		row(160, word("-500.000,00", 375, 160), word("2.500.000,00", 510, 160)),
	}}

	statement, err := (Parser{Clock: clock.Wall()}).Result(layout(page), input)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	if got.Info.CustomerName == nil || *got.Info.CustomerName != "BUDI" {
		t.Errorf("customer name = %v", got.Info.CustomerName)
	}
	if got.Info.Branch == nil || *got.Info.Branch != "KCP TEST" {
		t.Errorf("branch = %v", got.Info.Branch)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Errorf("currency = %v", got.Info.Currency)
	}
	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "1450011162753" {
		t.Errorf("account number = %v", got.Info.AccountNumber)
	}
	if got.TransactionCount != 2 {
		t.Fatalf("transactions = %d, want 2", got.TransactionCount)
	}
	credit, debit := got.Transactions[0], got.Transactions[1]
	if !credit.IsCredit || credit.Amount != 1000000 || credit.RunningBalance != 3000000 {
		t.Errorf("credit = %+v", credit)
	}
	if debit.IsCredit || debit.Amount != 500000 {
		t.Errorf("debit = %+v", debit)
	}
	if got.TotalCreditAmount != 1000000 || got.TotalDebitAmount != 500000 {
		t.Errorf("totals = %+v", got)
	}
	if got.OpeningBalance != 2000000 || got.ClosingBalance != 2500000 {
		t.Errorf("balances: opening %v closing %v", got.OpeningBalance, got.ClosingBalance)
	}
}

func TestConsolidatedNeedsBothDatesAndADMarker(t *testing.T) {
	header := row(70, word("Rincian", 10, 70), word("Transaksi", 60, 70), word("DEBIT", 450, 70),
		word("KREDIT", 520, 70), word("SALDO", 580, 70))
	page := pdfdoc.Page{Rows: []pdfdoc.Row{
		row(5, word("Rekening", 10, 5), word("Koran", 55, 5)),
		row(8, word("Statement", 10, 8), word("of", 70, 8), word("Account", 90, 8)),
		row(20, word("Periode", 10, 20), word("/", 70, 20), word("Period:", 80, 20),
			word("01/06/2026", 130, 20), word("-", 190, 20), word("30/06/2026", 200, 20)),
		row(30, word("BUDI", 10, 30), word("SANTOSO", 50, 30)),
		row(50, word("145-00-1531581-1", 35, 50), word("Tabungan", 120, 50),
			word("KCP", 230, 50), word("TEST", 270, 50)),
		header,
		row(90, word("01/06", 45, 90), word("01/06", 95, 90), word("TRANSFER", 120, 90),
			word("KELUAR", 180, 90), word("1,000,000.00", 460, 90), word("D", 520, 90),
			word("2,000,000.00", 580, 90)),
		row(110, word("02/06", 45, 110), word("02/06", 95, 110), word("GAJI", 120, 110),
			word("5,000,000.00", 460, 110), word("7,000,000.00", 580, 110)),
		// A row with only one date is the opening balance, not a transaction.
		row(130, word("03/06", 45, 130), word("SALDO", 120, 130), word("7,000,000.00", 580, 130)),
	}}

	statement, err := (Parser{Clock: clock.Wall()}).Result(layout(page), input)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := statement.(Statement)

	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "145-00-1531581-1" {
		t.Errorf("account number = %v", got.Info.AccountNumber)
	}
	if got.Info.Branch == nil || *got.Info.Branch != "KCP TEST" {
		t.Errorf("branch = %v", got.Info.Branch)
	}
	if got.Info.CustomerName == nil || *got.Info.CustomerName != "BUDI SANTOSO" {
		t.Errorf("customer name = %v", got.Info.CustomerName)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Errorf("currency = %v", got.Info.Currency)
	}
	if got.TransactionCount != 2 {
		t.Fatalf("transactions = %v, want 2", got.TransactionCount)
	}
	// The period supplies the year the template omits.
	if got.Transactions[0].TransactionDate == nil ||
		*got.Transactions[0].TransactionDate != "2026-06-01T00:00:00" {
		t.Errorf("date = %v", got.Transactions[0].TransactionDate)
	}
	if got.Transactions[0].IsCredit {
		t.Errorf("the D marker should make the first row a debit: %+v", got.Transactions[0])
	}
	if !got.Transactions[1].IsCredit {
		t.Errorf("the row without D should be a credit: %+v", got.Transactions[1])
	}
}

// The consolidated template prints "DD/MM" only, so a year is inferred from the
// period; without one it falls back to the clock rather than to zero.
func TestConsolidatedFallsBackToTheClockForTheYear(t *testing.T) {
	fixed := clock.Fixed{T: time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)}
	parser := Parser{Clock: fixed}

	if got := parser.clockYear(nil); got != 2027 {
		t.Errorf("clockYear(nil) = %d, want 2027", got)
	}
	periode := "01/06/2026 - 30/06/2026"
	if got := parser.clockYear(&periode); got != 2026 {
		t.Errorf("clockYear(%q) = %d, want 2026", periode, got)
	}
	// Two-digit years are read as 20xx.
	short := "01/06/26 - 30/06/26"
	if got := parser.clockYear(&short); got != 2026 {
		t.Errorf("clockYear(%q) = %d, want 2026", short, got)
	}
}

// A day that does not exist in the month is dropped, not rolled forward the way
// time.Date would.
func TestConsolidatedRejectsImpossibleDay(t *testing.T) {
	if _, ok := consolidatedShortDate("31/02", 2026); ok {
		t.Error("31/02 was accepted")
	}
	if _, ok := consolidatedShortDate("15/02", 2026); !ok {
		t.Error("15/02 was rejected")
	}
}
