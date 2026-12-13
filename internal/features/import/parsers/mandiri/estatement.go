package mandiri

import (
	"regexp"
	"strconv"
	"strings"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/stmt"
)

// e-Statement columns. The description column ends at 350 rather than its
// printed edge so it never swallows the amount that starts at 360.
var (
	eStatementDate    = stmt.Column{Start: 45, End: 100, Tolerance: 5}
	eStatementDesc    = stmt.Column{Start: 105, End: 350}
	eStatementAmount  = stmt.Column{Start: 360, End: 445}
	eStatementBalance = stmt.Column{Start: 500, End: 580}
)

var (
	// The amount carries its own sign: "+5.000,00" is money in.
	eStatementAmountRegex  = regexp.MustCompile(`^[+-][\d.]+,\d{2}$`)
	eStatementBalanceRegex = regexp.MustCompile(`^[\d.]+,\d{2}$`)
	eStatementTimeRegex    = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)
	eStatementAccountRow   = regexp.MustCompile(`^(\d{10,})$`)
)

// eStatementNoise are the running headers and footers of the e-Statement
// template, including the regulator banners printed at the bottom.
var eStatementNoise = []string{
	"e-statement", "menara mandiri", "nama/name", "cabang/branch",
	"tabungan payroll", "saldo awal", "saldo akhir", "nomor rekening",
	"mata uang", "dana masuk", "dana keluar", "1 of", "dicetak pada",
	"no tanggal keterangan", "no date remarks", "account number",
	"berizin dan diawasi oleh", "mandiri call 14000", "penjamin simpanan",
	"ini adalah batas akhir transaksi anda", "disclaimer",
	"merupakan peserta penjamin", "tunduk dan terikat",
	"syarat dan ketentuan livin",
}

// eStatementNoiseExact holds the one footer printed as a bare word.
var eStatementNoiseExact = map[string]bool{"rai": true}

var (
	eStatementCustomerName = regexp.MustCompile(`(?i)Nama/Name\s*:\s*(.+?)\s+Periode/Period`)
	eStatementPeriode      = regexp.MustCompile(
		`(?i)Periode/Period\s*:\s*(.+?)(?:\d+\s+dari|\d+\s+of)`,
	)
	eStatementBranch   = regexp.MustCompile(`(?i)Cabang/Branch\s*:\s*(.+?)\s+Dicetak`)
	eStatementCurrency = regexp.MustCompile(`(?i)Mata Uang/Currency\s*:\s*(\S+)`)
)

// parseEStatement reads the "e-Statement" template: a running counter, a bare
// date triplet, a description and one signed amount per transaction.
func parseEStatement(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	return parseEStatementInfo(pages), parseEStatementTransactions(pages)
}

func parseEStatementInfo(pages []pdfdoc.Page) BankInfo {
	var info BankInfo
	if len(pages) == 0 {
		return info
	}
	rows := pages[0].Rows

	// The header block is everything above the table header; the regexes need
	// it joined because each field is a "Label : value" line of its own.
	header := make([]string, 0, len(rows))
	for _, row := range rows {
		if eStatementTableHeader(row) {
			break
		}
		header = append(header, row.Content)
	}
	text := strings.Join(header, "\n")

	if match := eStatementCustomerName.FindStringSubmatch(text); match != nil {
		value := strings.TrimSpace(match[1])
		info.CustomerName = &value
	}
	if match := eStatementPeriode.FindStringSubmatch(text); match != nil {
		value := strings.TrimSpace(match[1])
		info.Periode = &value
	}
	if match := eStatementBranch.FindStringSubmatch(text); match != nil {
		value := strings.TrimSpace(match[1])
		info.Branch = &value
	}
	if match := eStatementCurrency.FindStringSubmatch(text); match != nil {
		value := strings.TrimSpace(match[1])
		info.Currency = &value
	}

	if info.AccountNumber == nil {
		for _, row := range rows {
			if match := eStatementAccountRow.FindStringSubmatch(
				strings.TrimSpace(row.Content),
			); match != nil {
				account := match[1]
				info.AccountNumber = &account
				break
			}
		}
	}
	return info
}

func parseEStatementTransactions(pages []pdfdoc.Page) []Transaction {
	var all []Transaction
	for _, page := range pages {
		all = append(all, eStatementPageTransactions(page.Rows)...)
	}
	return all
}

func eStatementPageTransactions(rows []pdfdoc.Row) []Transaction {
	afterHeader := false
	amountRows := make([]int, 0, len(rows))
	for index, row := range rows {
		if !afterHeader {
			if eStatementTableHeader(row) {
				afterHeader = true
			}
			continue
		}
		if strings.TrimSpace(row.Content) == "" {
			continue
		}
		if eStatementAmountRow(row.Words) {
			amountRows = append(amountRows, index)
		}
	}
	if len(amountRows) == 0 {
		return nil
	}

	transactions := make([]Transaction, 0, len(amountRows))
	for position, amountIndex := range amountRows {
		previous := -1
		if position > 0 {
			previous = amountRows[position-1]
		}
		amount, isCredit, balance := eStatementAmounts(rows[amountIndex].Words)

		var (
			date  *string
			parts []string
		)
		for index := amountIndex - 1; index > previous; index-- {
			row := rows[index]
			// The time row belongs to the transaction but carries no
			// description of its own, so it is skipped rather than ending the
			// backward scan.
			if eStatementTimeRow(row.Words) || eStatementTableHeader(row) {
				continue
			}
			if eStatementNoiseRow(row) {
				break
			}
			if date == nil {
				if parsed, ok := eStatementDateRow(row.Words); ok {
					value := parsed
					date = &value
					continue
				}
			}
			if text := description(row.Words, eStatementDesc); text != "" {
				parts = append([]string{text}, parts...)
			}
		}

		// The row under the amount row is always the time row, which carries
		// the counterparty name and account number.
		if amountIndex+1 < len(rows) {
			row := rows[amountIndex+1]
			if !eStatementTableHeader(row) && !eStatementNoiseRow(row) {
				if text := description(row.Words, eStatementDesc); text != "" {
					parts = append(parts, text)
				}
			}
		}
		if text := description(rows[amountIndex].Words, eStatementDesc); text != "" {
			parts = append(parts, text)
		}

		transactions = append(transactions, Transaction{
			TransactionDate: date,
			Description:     strings.Join(parts, " "),
			Amount:          amount,
			IsCredit:        isCredit,
			RunningBalance:  balance,
		})
	}
	return transactions
}

func eStatementTableHeader(row pdfdoc.Row) bool {
	content := strings.ToLower(row.Content)
	if strings.Contains(content, "tanggal") && strings.Contains(content, "keterangan") &&
		strings.Contains(content, "nominal") {
		return true
	}
	return strings.Contains(content, "no date") && strings.Contains(content, "remarks") &&
		strings.Contains(content, "amount")
}

func eStatementNoiseRow(row pdfdoc.Row) bool {
	content := strings.ToLower(strings.TrimSpace(row.Content))
	if content == "" {
		return true
	}
	if eStatementNoiseExact[content] {
		return true
	}
	for _, phrase := range eStatementNoise {
		if strings.Contains(content, phrase) {
			return true
		}
	}
	return false
}

func eStatementTimeRow(words []pdfdoc.Word) bool {
	for _, word := range wordsInColumn(words, eStatementDate) {
		if eStatementTimeRegex.MatchString(word.Text) {
			return true
		}
	}
	return false
}

func eStatementDateRow(words []pdfdoc.Word) (string, bool) {
	triplet := wordsInColumn(words, eStatementDate)
	if len(triplet) < 3 {
		return "", false
	}
	day, err := strconv.Atoi(triplet[0].Text)
	if err != nil {
		return "", false
	}
	month, ok := monthNumber(triplet[1].Text)
	if !ok {
		return "", false
	}
	year, err := strconv.Atoi(triplet[2].Text)
	if err != nil {
		return "", false
	}
	if day < 1 || day > 31 || year < 1900 || year > 2200 {
		return "", false
	}
	return formatDate(year, month, day), true
}

func eStatementAmountRow(words []pdfdoc.Word) bool {
	var hasAmount, hasBalance bool
	for _, word := range words {
		switch {
		case eStatementAmount.InPosition(word.X0) && eStatementAmountRegex.MatchString(word.Text):
			hasAmount = true
		case eStatementBalance.InPosition(word.X0) && eStatementBalanceRegex.MatchString(word.Text):
			hasBalance = true
		}
	}
	return hasAmount && hasBalance
}

func eStatementAmounts(words []pdfdoc.Word) (amount float64, isCredit bool, balance float64) {
	var amountText, balanceText string
	for _, word := range words {
		switch {
		case eStatementAmount.InPosition(word.X0) && eStatementAmountRegex.MatchString(word.Text):
			amountText = word.Text
		case eStatementBalance.InPosition(word.X0) && eStatementBalanceRegex.MatchString(word.Text):
			balanceText = word.Text
		}
	}
	// A missing amount is read as money in, which is what the legacy parser did
	// before it looked at the sign.
	isCredit = !strings.HasPrefix(amountText, "-")
	if amountText != "" {
		amount = parseIndonesian(strings.TrimLeft(amountText, "+-"))
	}
	if balanceText != "" {
		balance = parseIndonesian(balanceText)
	}
	return amount, isCredit, balance
}
