package permata

import (
	"testing"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

func hword(text string, x0, x1, top float64) pdfdoc.Word {
	return pdfdoc.Word{Text: text, X0: x0, X1: x1, Top: top, Bottom: top + 7}
}

func historyLayout() *pdfdoc.Layout {
	rows := []pdfdoc.Row{
		row(29.35, hword("TRANSACTION", 20, 93.62, 0), hword("HISTORY", 96.32, 141.36, 0)),
		row(
			45.94,
			hword(
				"01",
				20,
				27.62,
				0,
			),
			hword("Sep", 29.51, 42.45, 0),
			hword("2026", 44.34, 62.26, 0),
			hword("|", 64.15, 65.98, 0),
			hword("07:49:43", 67.87, 98.72, 0),
		),
		row(
			97.58,
			hword("Account", 24, 51.80, 0),
			hword("Name", 53.69, 72.95, 0),
			hword(
				"Bank",
				142,
				159.15,
				0,
			),
			hword("Perekonomian", 161.04, 208.70, 0),
			hword("Rakyat", 210.59, 233.80, 0),
			hword("Opening", 320, 348.19, 0),
			hword("Balance", 350.08, 376.99, 0),
			hword("1,580,199,510.00", 512.97, 571, 0),
		),
		row(
			107.85,
			hword(
				"Saraswati",
				142,
				174.42,
				0,
			),
			hword("Eka", 176.31, 188.89, 0),
			hword("Bumi", 190.78, 207.82, 0),
			hword("Total", 328, 344.90, 0),
			hword("Debit", 346.79, 364.31, 0),
			hword("1,500,040,000.00", 510.30, 571, 0),
		),
		row(
			126.94,
			hword(
				"Account",
				24,
				51.80,
				0,
			),
			hword("No.", 53.69, 65.01, 0),
			hword("0070-2162-599", 142, 195.26, 0),
			hword("Total", 328, 344.90, 0),
			hword("Credit", 346.79, 367.02, 0),
			hword("2,000,775,567.00", 508.96, 571, 0),
		),
		row(145.94,
			hword("Currency", 24, 54.32, 0), hword("IDR", 142, 153.84, 0),
			hword("Closing", 320, 344.77, 0), hword("Balance", 346.66, 373.57, 0),
			hword("2,080,935,077.00", 510.30, 571, 0)),
		row(
			164.94,
			hword("Period", 24, 45.33, 0),
			hword(
				"01",
				142,
				149.62,
				0,
			),
			hword("Aug", 151.51, 164.92, 0),
			hword("2026", 166.82, 184.73, 0),
			hword("-", 186.62, 189.28, 0),
			hword(
				"31",
				191.17,
				198.80,
				0,
			),
			hword("Aug", 200.69, 214.10, 0),
			hword("2026", 215.99, 233.91, 0),
		),
		row(201.58,
			hword("Transaction", 24, 63.22, 0), hword("Value", 78, 96.72, 0),
			hword("Transaction", 132, 171.22, 0), hword("Reference", 173.11, 207.47, 0),
			hword("No./", 209.36, 223.95, 0), hword("Description", 248, 285.62, 0),
			hword("Amount", 544.93, 571, 0)),
		historyDateRow(
			246.94,
			"31 Aug 2026",
			"01 Sep 2026",
			"PENDAPATAN BUNGA",
			"775,567.00",
			false,
		),
		historyDateRow(
			289.94,
			"31 Aug 2026",
			"31 Aug 2026",
			"TRF RTGS BANK NEGARA INDONESIA",
			"2,000,000,000.00",
			false,
		),
		row(
			300.81,
			hword("PT", 248, 257.02, 0),
			hword("7200", 319.39, 337.31, 0),
			hword("PT.", 339.20, 350.21, 0),
		),
		row(311.16, hword("(PERSERO),", 248, 288.98, 0), hword("TBK", 290.87, 305.41, 0)),
		historyDateRow(
			377.94,
			"20 Aug 2026",
			"20 Aug 2026",
			"239570PHC 601-PB KE GIRO BNI",
			"1,500,000,000.00",
			true,
		),
		historyDateRow(
			420.94,
			"01 Aug 2026",
			"01 Aug 2026",
			"Biaya adm. bulan AGUSTUS 2026",
			"40,000.00",
			true,
		),
		row(
			814.81,
			hword("Page", 544.59, 559.02, 0),
			hword("1", 560.64, 563.33, 0),
			hword("of", 564.95, 570.68, 0),
			hword("1", 572.30, 575, 0),
		),
	}
	return &pdfdoc.Layout{Pages: []pdfdoc.Page{{Page: 1, Rows: rows}}, PageCount: 1}
}

func historyDateRow(
	top float64,
	posting, value, description, amount string,
	debit bool,
) pdfdoc.Row {
	words := []pdfdoc.Word{
		hword("31", 24, 31.62, 0), hword("Aug", 33.51, 46.93, 0), hword("2026", 48.82, 66.74, 0),
		hword("31", 78, 85.62, 0), hword("Aug", 87.51, 100.92, 0), hword("2026", 102.81, 120.74, 0),
		hword("-", 132, 134.66, 0),
	}
	if posting != "31 Aug 2026" {
		parts := splitDate(posting)
		words[0] = hword(parts[0], 24, 31.62, 0)
		words[1] = hword(parts[1], 33.51, 46.93, 0)
		words[2] = hword(parts[2], 48.82, 66.74, 0)
	}
	if value != "31 Aug 2026" {
		parts := splitDate(value)
		words[3] = hword(parts[0], 78, 85.62, 0)
		words[4] = hword(parts[1], 87.51, 100.92, 0)
		words[5] = hword(parts[2], 102.81, 120.74, 0)
	}
	x := 248.0
	for _, part := range splitWords(description) {
		words = append(words, hword(part, x, x+40, 0))
		x += 42
	}
	if debit {
		words = append(words, hword("-", 505.75, 508.41, 0))
	}
	words = append(words, hword(amount, 510.30, 571, 0))
	return row(top, words...)
}

func splitDate(value string) [3]string {
	var parts [3]string
	fields := splitWords(value)
	for index := range parts {
		if index < len(fields) {
			parts[index] = fields[index]
		}
	}
	return parts
}

func splitWords(value string) []string {
	fields := make([]string, 0, 8)
	current := ""
	for _, character := range value {
		if character == ' ' {
			if current != "" {
				fields = append(fields, current)
				current = ""
			}
			continue
		}
		current += string(character)
	}
	if current != "" {
		fields = append(fields, current)
	}
	return fields
}

func TestHistoryLayout(t *testing.T) {
	result, err := Parser{}.Result(
		scanpipe.Text{Layout: historyLayout()},
		scanpipe.Input{ID: "sha1", Filename: "permata-history.pdf", Size: 99},
	)
	if err != nil {
		t.Fatalf("Result: %v", err)
	}
	got := result.(Statement)

	if got.Info.AccountNumber == nil || *got.Info.AccountNumber != "0070-2162-599" {
		t.Fatalf("account = %v", got.Info.AccountNumber)
	}
	if got.Info.CustomerName == nil ||
		*got.Info.CustomerName != "Bank Perekonomian Rakyat Saraswati Eka Bumi" {
		t.Fatalf("customer = %v", got.Info.CustomerName)
	}
	if got.Info.Periode == nil || *got.Info.Periode != "01 Aug 2026 - 31 Aug 2026" {
		t.Fatalf("periode = %v", got.Info.Periode)
	}
	if got.Info.Currency == nil || *got.Info.Currency != "IDR" {
		t.Fatalf("currency = %v", got.Info.Currency)
	}
	if got.Info.ReportDate == nil || *got.Info.ReportDate != "2026-09-01T00:00:00" {
		t.Fatalf("report date = %v", got.Info.ReportDate)
	}

	if got.TransactionCount != 4 {
		t.Fatalf("transactions = %d, want 4", got.TransactionCount)
	}
	if got.OpeningBalance != 1580199510 {
		t.Fatalf("opening = %v", got.OpeningBalance)
	}
	if got.ClosingBalance != 2080935077 {
		t.Fatalf("closing = %v", got.ClosingBalance)
	}
	if got.TotalCredit != 2 || got.TotalCreditAmount != 2000775567 {
		t.Fatalf("credit = %d/%v", got.TotalCredit, got.TotalCreditAmount)
	}
	if got.TotalDebit != 2 || got.TotalDebitAmount != 1500040000 {
		t.Fatalf("debit = %d/%v", got.TotalDebit, got.TotalDebitAmount)
	}

	first := got.Transactions[0]
	if first.TransactionDate == nil || *first.TransactionDate != "2026-08-31T00:00:00" {
		t.Fatalf("first date = %v", first.TransactionDate)
	}
	if first.ValutaDate == nil || *first.ValutaDate != "2026-09-01T00:00:00" {
		t.Fatalf("first value date = %v", first.ValutaDate)
	}
	if first.CreditAmount != 775567 || first.RunningBalance != 1580975077 {
		t.Fatalf("first amounts = %+v", first)
	}

	// The reference and narrative wrap over the rows below the dated line.
	if got.Transactions[1].Description != "TRF RTGS BANK NEGARA INDONESIA PT 7200 PT. (PERSERO), TBK" {
		t.Fatalf("second description = %q", got.Transactions[1].Description)
	}
	if got.Transactions[1].CreditAmount != 2000000000 ||
		got.Transactions[1].RunningBalance != 3580975077 {
		t.Fatalf("second amounts = %+v", got.Transactions[1])
	}

	third := got.Transactions[2]
	if third.DebitAmount != 1500000000 || third.CreditAmount != 0 ||
		third.RunningBalance != 2080975077 {
		t.Fatalf("third amounts = %+v", third)
	}
	fourth := got.Transactions[3]
	if fourth.DebitAmount != 40000 || fourth.RunningBalance != 2080935077 {
		t.Fatalf("fourth amounts = %+v", fourth)
	}

	if issues := (Validator{}).Validate(got); len(issues) != 0 {
		t.Fatalf("healthy history issues = %+v", issues)
	}
}

func TestParseHistoryAmount(t *testing.T) {
	cases := map[string]float64{
		"1,580,199,510.00": 1580199510,
		"775,567.00":       775567,
		"(1,000.00)":       -1000,
	}
	for input, want := range cases {
		got, err := parseHistoryAmount(input)
		if err != nil {
			t.Fatalf("parseHistoryAmount(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("parseHistoryAmount(%q) = %v, want %v", input, got, want)
		}
	}
}

// A dash in the description column is an empty-cell placeholder, not a sign.
// The 17 Oct 2026 credit prints "... 09:03:10 -" with the amount 41 points to
// the right; reading that dash as a minus moved 50,000,000 from credit to debit.
func TestHistoryAmountIgnoresDescriptionDash(t *testing.T) {
	credit := []pdfdoc.Word{
		hword("PB", 248, 260, 0),
		hword("09:03:10", 400, 430, 0),
		hword("-", 476.03, 478.69, 0),
		hword("50,000,000.00", 520.02, 571, 0),
	}
	amount, negative, ok := historyAmount(credit)
	if !ok || negative || amount != 50000000 {
		t.Fatalf("description dash: amount=%v negative=%v ok=%v", amount, negative, ok)
	}

	debit := []pdfdoc.Word{
		hword("275326PHC", 248, 290, 0),
		hword("-", 505.75, 508.41, 0),
		hword("1,800,000,000.00", 510.30, 571, 0),
	}
	amount, negative, ok = historyAmount(debit)
	if !ok || !negative || amount != 1800000000 {
		t.Fatalf("adjacent sign: amount=%v negative=%v ok=%v", amount, negative, ok)
	}
}
