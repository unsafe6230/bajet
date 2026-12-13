package bjb

import (
	"strings"
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func word(text string, x0, x1, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x1, Top: top, Bottom: top + 7}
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

// transactionRow is one printed dated line: the sequence number, the two
// named-month dates, optional inline narration and the right-aligned amounts.
func transactionRow(
	number string,
	top float64,
	posting, effective string,
	inline, debit, credit, balance string,
) pdfdoc.Row {
	words := []pdfdoc.Word{
		word(number, 33, 37, top),
		word(strings.Split(posting, " ")[0], 66.9, 74.7, top),
		word(strings.Split(posting, " ")[1], 76.6, 85.6, top),
		word(strings.Split(posting, " ")[2], 87.5, 103.1, top),
		word(strings.Split(effective, " ")[0], 136.9, 144.7, top),
		word(strings.Split(effective, " ")[1], 146.6, 155.6, top),
		word(strings.Split(effective, " ")[2], 157.5, 173.1, top),
	}
	if inline != "" {
		words = append(words, word(inline, 195, 300, top))
	}
	if debit != "" {
		words = append(words, word(debit, 366.6, 425, top))
	}
	if credit != "" {
		words = append(words, word(credit, 436.6, 495, top))
	}
	words = append(words, word(balance, 506.6, 565, top))
	return row(words...)
}

func descriptionRow(text string, top float64) pdfdoc.Row {
	words := make([]pdfdoc.Word, 0, 4)
	x := 195.0
	for _, part := range strings.Split(text, " ") {
		width := float64(len(part))*4 + 4
		words = append(words, word(part, x, x+width, top))
		x += width + 2
	}
	return row(words...)
}

func statementLayout() *pdfdoc.Layout {
	first := pdfdoc.Page{Page: 1, Rows: []pdfdoc.Row{
		row(word("Period", 20, 46, 91.45), word("31", 100, 110, 91.45),
			word("Jul", 112.5, 124, 91.45), word("2026", 126.5, 146.5, 91.45),
			word("-", 149, 152, 91.45), word("31", 154.5, 164.5, 91.45),
			word("Aug", 167, 183, 91.45), word("2026", 185.5, 205.5, 91.45),
			word("Alamat", 340, 368, 91.45), word("JL", 420, 429.5, 91.45),
			word("BY", 432, 444, 91.45), word("PASS", 446.5, 470.5, 91.45),
			word("NGURAH", 473, 512, 91.45), word("RAI", 514.5, 529.5, 91.45),
			word("NO", 532, 545.5, 91.45), word("18X", 548, 564, 91.45)),
		row(word("Corporate", 20, 60, 111.45), word("BPR", 100, 118.5, 111.45),
			word("SARASWATI", 121, 174, 111.45), word("EKABUMI.PT", 176.5, 231, 111.45),
			word("KEL", 420, 437, 111.45), word("KUTA", 439.5, 463.5, 111.45)),
		row(word("Account", 20, 52.5, 131.45), word("0072471067001", 100, 165, 131.45),
			word("-", 167.5, 170.5, 131.45), word("BPR", 173, 191.5, 131.45),
			word("SARASWATI", 194, 247, 131.45), word("E", 249.5, 255.5, 131.45),
			word("KEC", 420, 438.5, 131.45), word("KUTA", 441, 465, 131.45)),
		row(word("Product", 20, 51, 151.45), word("Giro", 100, 117, 151.45),
			word("Antar", 119.5, 141, 151.45), word("Bank", 143.5, 164, 151.45),
			word("Pasiva", 166.5, 193.5, 151.45)),
		row(word("Branch", 20, 48.5, 171.45), word("0310", 100, 120, 171.45),
			word("-", 122.5, 125.5, 171.45), word("CABANG", 128, 166, 171.45),
			word("DENPASAR", 168.5, 218, 171.45)),
		row(word("Currency", 20, 56.5, 191.45), word("IDR", 100, 115.5, 191.45)),
		row(word("Print", 20, 38.5, 211.45), word("Date", 41, 60, 211.45),
			word("01", 100, 110, 211.45), word("Sep", 112.5, 128.5, 211.45),
			word("2026", 131, 151, 211.45), word("07:55:02", 153.5, 188.5, 211.45),
			word("Oleh", 241, 260, 211.45), word("PT.BPR", 267, 299.5, 211.45),
			word("SARASWATI", 302, 355, 211.45)),
		row(word("No", 30.5, 39.5, 258.11), word("Posting", 65, 88.3, 258.11),
			word("Date", 90.3, 105, 258.11), word("Effective", 133.2, 160, 258.11),
			word("Date", 162, 176.8, 258.11), word("Narasi", 264.9, 285.1, 258.11),
			word("Debit", 365.1, 381.4, 258.11), word("Transaction", 383.4, 419.9, 258.11),
			word("Credit", 433.9, 452.6, 258.11), word("Transaction", 454.5, 491.1, 258.11),
			word("Balance", 519.8, 545.1, 258.11)),
		transactionRow("1", 298.11, "31 Jul 2026", "31 Jul 2026",
			"A641260731000010 625 KR -Pencairan Pinjaman",
			"", "10,000,000,000.00", "10,756,192,135.00"),
		descriptionRow("L7150310RTGS KE BAK BNI AN PT BPR", 330.06),
		transactionRow("2", 338.11, "31 Jul 2026", "31 Jul 2026",
			"SARASWATI EKABUMIREK 0153601484 KET",
			"10,000,030,000.00", "", "756,162,135.00"),
		descriptionRow("PENC LINKAGE BJB", 346.16),
		descriptionRow("51110800248 0706-800459-360/N920-0706/TARIK", 374.08),
		transactionRow("3", 378.11, "31 Jul 2026", "01 Aug 2026",
			"920 KR -Bunga", "", "275,359.00", "756,437,494.00"),
		row(word("Page", 514.65, 533.3, 799.29), word("1", 535.6, 540, 799.29),
			word("of", 542.2, 548.9, 799.29), word("6", 551.1, 555.6, 799.29)),
		row(word("0", 40, 45.6, 803.35)),
	}}

	second := pdfdoc.Page{Page: 2, Rows: []pdfdoc.Row{
		row(word("No", 30.5, 39.5, 37.11), word("Posting", 65, 88.3, 37.11),
			word("Date", 90.3, 105, 37.11), word("Effective", 133.2, 160, 37.11),
			word("Date", 162, 176.8, 37.11), word("Narasi", 264.9, 285.1, 37.11),
			word("Debit", 365.1, 381.4, 37.11), word("Transaction", 383.4, 419.9, 37.11),
			word("Credit", 433.9, 452.6, 37.11), word("Transaction", 454.5, 491.1, 37.11),
			word("Balance", 519.8, 545.1, 37.11)),
		descriptionRow("SPBU PENGOSEKAN UBUD GI", 73.08),
		transactionRow("4", 77.11, "03 Aug 2026", "03 Aug 2026",
			"", "80,000,000.00", "", "676,437,494.00"),
		descriptionRow("OPERASIONAL", 81.13),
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

	if statement.Info.Product == nil || *statement.Info.Product != "Giro Antar Bank Pasiva" {
		t.Fatalf("product = %v", statement.Info.Product)
	}
	if statement.Info.AccountNumber == nil || *statement.Info.AccountNumber != "0072471067001" {
		t.Fatalf("account = %v", statement.Info.AccountNumber)
	}
	if statement.Info.AccountName == nil || *statement.Info.AccountName != "BPR SARASWATI E" {
		t.Fatalf("account name = %v", statement.Info.AccountName)
	}
	if statement.Info.CustomerName == nil ||
		*statement.Info.CustomerName != "BPR SARASWATI EKABUMI.PT" {
		t.Fatalf("customer = %v", statement.Info.CustomerName)
	}
	if statement.Info.CustomerAddress == nil ||
		*statement.Info.CustomerAddress != "JL BY PASS NGURAH RAI NO 18X\nKEL KUTA\nKEC KUTA" {
		t.Fatalf("address = %v", statement.Info.CustomerAddress)
	}
	if statement.Info.Branch == nil || *statement.Info.Branch != "0310 - CABANG DENPASAR" {
		t.Fatalf("branch = %v", statement.Info.Branch)
	}
	if statement.Info.Periode == nil || *statement.Info.Periode != "31 Jul 2026 - 31 Aug 2026" {
		t.Fatalf("periode = %v", statement.Info.Periode)
	}
	if statement.Info.Currency == nil || *statement.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", statement.Info.Currency)
	}
	if statement.Info.ReportDate == nil || *statement.Info.ReportDate != "2026-09-01T00:00:00" {
		t.Fatalf("report date = %v", statement.Info.ReportDate)
	}

	if statement.TransactionCount != 4 {
		t.Fatalf("transaction_count = %d, want 4", statement.TransactionCount)
	}
	if statement.OpeningBalance != 756192135 {
		t.Fatalf("opening = %v", statement.OpeningBalance)
	}
	if statement.ClosingBalance != 676437494 {
		t.Fatalf("closing = %v", statement.ClosingBalance)
	}
	if statement.TotalDebitAmount != 10080030000 || statement.TotalCreditAmount != 10000275359 {
		t.Fatalf(
			"totals debit=%v credit=%v",
			statement.TotalDebitAmount,
			statement.TotalCreditAmount,
		)
	}
	if statement.TotalDebit != 2 || statement.TotalCredit != 2 {
		t.Fatalf("counts debit=%d credit=%d", statement.TotalDebit, statement.TotalCredit)
	}

	first := statement.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-07-31T00:00:00" {
		t.Fatalf("date = %v", first.TransactionDate)
	}
	if first.ValueDate == nil || *first.ValueDate != "2026-07-31T00:00:00" {
		t.Fatalf("value date = %v", first.ValueDate)
	}
	if first.CreditAmount != 10000000000 || first.RunningBalance != 10756192135 {
		t.Fatalf("first credit = %v balance = %v", first.CreditAmount, first.RunningBalance)
	}

	// The reference line is printed above the dated row and the narrative
	// below it; both belong to the same transaction, in printed order.
	second := statement.Transactions[1]
	want := "L7150310RTGS KE BAK BNI AN PT BPR\n" +
		"SARASWATI EKABUMIREK 0153601484 KET\n" +
		"PENC LINKAGE BJB"
	if second.Description != want {
		t.Fatalf("second description = %q, want %q", second.Description, want)
	}
	if second.DebitAmount != 10000030000 || second.ValueDate == nil ||
		*second.ValueDate != "2026-07-31T00:00:00" {
		t.Fatalf("second debit = %v value date = %v", second.DebitAmount, second.ValueDate)
	}

	third := statement.Transactions[2]
	if third.Description != "51110800248 0706-800459-360/N920-0706/TARIK\n920 KR -Bunga" {
		t.Fatalf("third description = %q", third.Description)
	}
	if third.ValueDate == nil || *third.ValueDate != "2026-08-01T00:00:00" {
		t.Fatalf("third value date = %v", third.ValueDate)
	}

	fourth := statement.Transactions[3]
	if fourth.Description != "SPBU PENGOSEKAN UBUD GI\nOPERASIONAL" {
		t.Fatalf("fourth description = %q", fourth.Description)
	}
}

// The page header is reprinted on every transaction page and the footer sits
// below the table; neither may become a description of a transaction.
func TestHeaderAndFooterAreNotDescriptions(t *testing.T) {
	result, err := (Parser{}).Result(scanpipe.Text{Layout: statementLayout()}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, transaction := range result.(Statement).Transactions {
		for _, noise := range []string{"Posting", "Narasi", "Balance", "Page"} {
			if strings.Contains(transaction.Description, noise) {
				t.Fatalf("description %q contains header/footer %q", transaction.Description, noise)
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
		"10,000,000,000.00": 10000000000,
		"275,359.00":        275359,
		"0.00":              0,
	}
	for text, want := range cases {
		got, ok := parseAmount(text)
		if !ok || got != want {
			t.Fatalf("parseAmount(%q) = %v, %v; want %v", text, got, ok, want)
		}
	}
}

func TestValidator(t *testing.T) {
	result, err := (Parser{}).Result(scanpipe.Text{Layout: statementLayout()}, scanpipe.Input{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if issues := (Validator{}).Validate(result); len(issues) != 0 {
		t.Fatalf("healthy statement issues = %+v", issues)
	}

	broken := result.(Statement)
	broken.Transactions[2].RunningBalance++
	if issues := (Validator{}).Validate(broken); len(issues) == 0 {
		t.Fatal("a moved running balance must be reported")
	}
}

func TestSplitAccount(t *testing.T) {
	account, name := splitAccount("0072471067001 - BPR SARASWATI E")
	if account != "0072471067001" || name != "BPR SARASWATI E" {
		t.Fatalf("account=%q name=%q", account, name)
	}
	account, name = splitAccount("0072471067001")
	if account != "0072471067001" || name != "" {
		t.Fatalf("account=%q name=%q", account, name)
	}
}
