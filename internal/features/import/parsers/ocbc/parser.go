package ocbc

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// OCBC right-aligns its amounts, so the columns are matched on the right edge
// of a word (x1) instead of the left. The ranges are narrow on purpose: they
// are the right edges of the printed amounts, copied from the legacy parser.
var (
	dateColumn      = stmt.Column{Start: 25, End: 80}
	valueDateColumn = stmt.Column{Start: 80, End: 130}
	descriptionCol  = stmt.Column{Start: 125, End: 340}
	debitColumn     = stmt.Column{Start: 395, End: 405}
	creditColumn    = stmt.Column{Start: 470, End: 480}
	balanceColumn   = stmt.Column{Start: 558, End: 567}
)

var (
	dateRegex       = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
	amountRegex     = regexp.MustCompile(`^-?[\d,]+\.\d{2}$`)
	accountRegex    = regexp.MustCompile(`(?i)NOMOR\s+REKENING\s*:\s*(\d+)\s*-\s*(.+)`)
	branchRegex     = regexp.MustCompile(`(?i)CABANG\s*:\s*(.+)`)
	periodeRegex    = regexp.MustCompile(`(?i)PERIODE\s*:\s*(.+)`)
	currencyRegex   = regexp.MustCompile(`(?i)MATA\s+UANG\s*:\s*(\w+)`)
	reportDateRegex = regexp.MustCompile(`(?i)TANGGAL\s+PERCETAKAN\s*:\s*(\d{1,2}\s+\w+\s+\d{4})`)
	indoDateRegex   = regexp.MustCompile(`^(\d{1,2})\s+(\w+)\s+(\d{4})$`)
)

var indonesianMonths = map[string]time.Month{
	"januari": time.January, "februari": time.February, "maret": time.March,
	"april": time.April, "mei": time.May, "juni": time.June,
	"juli": time.July, "agustus": time.August, "september": time.September,
	"oktober": time.October, "november": time.November, "desember": time.December,
}

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("ocbc: source returned no layout")

// Parser implements scanpipe.Direct.
type Parser struct{}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, transactions, opening, err := parseDocument(text.Layout.Pages)
	if err != nil {
		return nil, err
	}

	statement := Statement{
		Info:             info,
		Transactions:     transactions,
		TransactionCount: len(transactions),
		OpeningBalance:   opening,
		ClosingBalance:   opening,
	}
	if len(transactions) > 0 {
		statement.ClosingBalance = transactions[len(transactions)-1].RunningBalance
	}
	credits := make([]float64, 0, len(transactions))
	debits := make([]float64, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.CreditAmount > 0 {
			statement.TotalCredit++
			credits = append(credits, transaction.CreditAmount)
		}
		if transaction.DebitAmount > 0 {
			statement.TotalDebit++
			debits = append(debits, transaction.DebitAmount)
		}
	}
	statement.TotalCreditAmount = stmt.SumCompensated(credits)
	statement.TotalDebitAmount = stmt.SumCompensated(debits)
	return statement, nil
}

func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction, float64, error) {
	var info BankInfo
	if len(pages) > 0 {
		info = parseInfo(pages[0])
	}

	found := make([]*Transaction, 0, 64)
	var pending *Transaction
	pendingDescription := ""
	opening := 0.0

	for _, page := range pages {
		rows := page.Rows
		for index, row := range rows {
			if isOpeningBalanceRow(row) {
				opening = openingBalance(row)
				continue
			}

			if isTransactionRow(row) {
				description := rowText(row)
				if description == "" && pendingDescription != "" {
					description = pendingDescription
				}
				pendingDescription = ""

				transaction, err := parseTransactionRow(row, description)
				if err != nil {
					return BankInfo{}, nil, 0, err
				}
				if pending != nil {
					found = append(found, pending)
				}
				pending = transaction
				continue
			}

			if !isDescriptionRow(row) {
				continue
			}

			// A description line printed immediately above the date row belongs
			// to the upcoming transaction; everything else continues the
			// current one. The 3-point comparison is the legacy tolerance for
			// "same line, different column".
			hasNext := index+1 < len(rows)
			if hasNext {
				next := rows[index+1]
				if isTransactionRow(next) && len(next.Words) > 0 && len(row.Words) > 0 &&
					abs(next.Words[0].Top-row.Words[0].Top) <= 3 {
					pendingDescription = rowText(row)
					continue
				}
			}

			if pending != nil {
				if continuation := rowText(row); continuation != "" {
					if pending.Description == "" {
						pending.Description = continuation
					} else {
						pending.Description += "\n" + continuation
					}
				}
			}
		}
	}
	if pending != nil {
		found = append(found, pending)
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions, opening, nil
}

// parseInfo reads the header block, which is laid out in two columns on page 1:
// labels on the right, customer name and address on the left.
func parseInfo(page pdfdoc.Page) BankInfo {
	info := BankInfo{}
	addressLines := make([]string, 0, 4)
	expectName := false
	expectAddress := false

	for _, row := range page.Rows {
		content := strings.TrimSpace(row.Content)
		if content == "" {
			continue
		}

		if match := accountRegex.FindStringSubmatch(
			content,
		); match != nil &&
			info.AccountNumber == nil {
			account := match[1]
			product := strings.TrimSpace(match[2])
			info.AccountNumber = &account
			info.Product = &product
			continue
		}
		if match := branchRegex.FindStringSubmatch(content); match != nil && info.Branch == nil {
			branch := strings.TrimSpace(match[1])
			info.Branch = &branch
			continue
		}
		if match := periodeRegex.FindStringSubmatch(content); match != nil && info.Periode == nil {
			periode := strings.TrimSpace(match[1])
			info.Periode = &periode
			continue
		}
		if match := currencyRegex.FindStringSubmatch(
			content,
		); match != nil &&
			info.Currency == nil {
			currency := match[1]
			info.Currency = &currency
			continue
		}
		if match := reportDateRegex.FindStringSubmatch(
			content,
		); match != nil &&
			info.ReportDate == nil {
			info.ReportDate = parseIndonesianDate(match[1])
		}

		if len(row.Words) == 0 || row.Words[0].Top >= 220 {
			continue
		}
		if strings.HasPrefix(strings.ToLower(content), "kepada yth") {
			expectName = true
			continue
		}

		left := make([]string, 0, 8)
		for _, word := range row.Words {
			if word.X1 <= 280 {
				left = append(left, word.Text)
			}
		}
		leftText := strings.TrimSpace(strings.Join(left, " "))
		if leftText == "" {
			continue
		}
		switch {
		case expectName:
			name := leftText
			info.CustomerName = &name
			expectName = false
			expectAddress = true
		case expectAddress:
			addressLines = append(addressLines, leftText)
		}
	}

	if len(addressLines) > 0 {
		address := strings.Join(addressLines, "\n")
		info.CustomerAddress = &address
	}
	return info
}

func isTransactionRow(row pdfdoc.Row) bool {
	if len(row.Words) < 2 {
		return false
	}
	first, second := row.Words[0], row.Words[1]
	return dateRegex.MatchString(first.Text) && dateColumn.InPosition(first.X0) &&
		dateRegex.MatchString(second.Text) && valueDateColumn.InPosition(second.X0)
}

func descriptionWords(row pdfdoc.Row) []pdfdoc.Word {
	out := make([]pdfdoc.Word, 0, 8)
	for _, word := range row.Words {
		if descriptionCol.InPosition(word.X0) {
			out = append(out, word)
		}
	}
	return out
}

func isDescriptionRow(row pdfdoc.Row) bool {
	if len(row.Words) == 0 || row.Words[0].X0 < descriptionCol.Start {
		return false
	}
	// The page header repeats above the table and must not be appended.
	if row.Words[0].Top < 250 {
		return false
	}
	if len(descriptionWords(row)) == 0 {
		return false
	}
	// Footers start at the left margin, so any word reaching past the column
	// disqualifies the row.
	for _, word := range row.Words {
		if strings.TrimSpace(word.Text) == "" {
			continue
		}
		if word.X1 > descriptionCol.End {
			return false
		}
	}
	return true
}

func rowText(row pdfdoc.Row) string {
	parts := make([]string, 0, 8)
	for _, word := range descriptionWords(row) {
		parts = append(parts, word.Text)
	}
	return strings.Join(parts, " ")
}

func isOpeningBalanceRow(row pdfdoc.Row) bool {
	if len(row.Words) < 2 {
		return false
	}
	return strings.ToLower(row.Words[0].Text) == "saldo" &&
		strings.ToLower(row.Words[1].Text) == "awal"
}

func openingBalance(row pdfdoc.Row) float64 {
	for index := len(row.Words) - 1; index >= 0; index-- {
		word := row.Words[index]
		if amountRegex.MatchString(word.Text) && balanceColumn.InPosition(word.X1) {
			value, ok := parseAmount(word.Text)
			if !ok {
				return 0
			}
			return value
		}
	}
	return 0
}

func parseTransactionRow(row pdfdoc.Row, description string) (*Transaction, error) {
	transactionDate, err := parseDate(row.Words[0].Text)
	if err != nil {
		return nil, err
	}
	valueDate, err := parseDate(row.Words[1].Text)
	if err != nil {
		return nil, err
	}
	transaction := &Transaction{
		TransactionDate: transactionDate,
		ValueDate:       valueDate,
		Description:     description,
	}
	if transaction.Description == "" {
		transaction.Description = rowText(row)
	}

	for _, word := range row.Words[2:] {
		if !amountRegex.MatchString(word.Text) {
			continue
		}
		value, ok := parseAmount(word.Text)
		if !ok {
			continue
		}
		switch {
		case debitColumn.InPosition(word.X1):
			transaction.DebitAmount = value
		case creditColumn.InPosition(word.X1):
			transaction.CreditAmount = value
		case balanceColumn.InPosition(word.X1):
			transaction.RunningBalance = value
		}
	}
	return transaction, nil
}

func parseDate(text string) (*string, error) {
	parsed, err := time.Parse("02/01/2006", text)
	if err != nil {
		return nil, fmt.Errorf("ocbc: transaction date %q: %w", text, err)
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted, nil
}

func parseIndonesianDate(text string) *string {
	match := indoDateRegex.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return nil
	}
	month, ok := indonesianMonths[strings.ToLower(match[2])]
	if !ok {
		return nil
	}
	day, err := strconv.Atoi(match[1])
	if err != nil {
		return nil
	}
	year, err := strconv.Atoi(match[3])
	if err != nil {
		return nil
	}
	formatted := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format("2006-01-02T15:04:05")
	return &formatted
}

// parseAmount removes the thousand separator only: OCBC prints "1,234.56".
func parseAmount(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
