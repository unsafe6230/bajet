package permata

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/stmt"
)

// The "Transaction History" export is a different Permata statement from the
// "Rekening Koran" the rest of this slice reads: it prints named-month dates,
// one signed amount column instead of separate debit and credit columns, and a
// summary block with the opening and closing balances. It shares a document
// type with the Rekening Koran, so the layout is detected before parsing.
var (
	historyPostingColumn = stmt.Column{Start: 20, End: 75}
	historyValueColumn   = stmt.Column{Start: 74, End: 125}
	historyAmountEdge    = 571.0
	historyDescription   = stmt.Column{Start: 240, End: 500}
)

var (
	historyTitle    = regexp.MustCompile(`(?i)TRANSACTION\s+HISTORY`)
	historyDayRegex = regexp.MustCompile(`^\d{1,2}$`)
)

// historyMonths maps the month names this export prints to their number. Both
// English and Indonesian names occur across Permata exports.
var historyMonths = map[string]int{
	"JAN": 1, "JANUARI": 1,
	"FEB": 2, "FEBRUARI": 2,
	"MAR": 3, "MARET": 3,
	"APR": 4, "APRIL": 4,
	"MAY": 5, "MEI": 5,
	"JUN": 6, "JUNI": 6,
	"JUL": 7, "JULI": 7,
	"AUG": 8, "AGU": 8, "AGUSTUS": 8,
	"SEP": 9, "SEPTEMBER": 9,
	"OCT": 10, "OKT": 10, "OKTOBER": 10,
	"NOV": 11, "NOVEMBER": 11,
	"DEC": 12, "DES": 12, "DESEMBER": 12,
}

// historySummary is the block printed on the right of the header. The booleans
// separate "the statement printed zero" from "the statement printed nothing".
type historySummary struct {
	opening        float64
	hasOpening     bool
	closing        float64
	hasClosing     bool
	totalDebit     float64
	hasTotalDebit  bool
	totalCredit    float64
	hasTotalCredit bool
}

// isTransactionHistory reports whether this document uses the Transaction
// History layout. It is checked before the Rekening Koran parser so the old
// layout keeps its existing path untouched.
func isTransactionHistory(pages []pdfdoc.Page) bool {
	for _, page := range pages {
		for _, row := range page.Rows {
			if historyTitle.MatchString(row.Content) {
				return true
			}
		}
	}
	return false
}

// parseHistory reads the header and the transaction table of one Transaction
// History statement. The table prints a signed amount, so debit and credit come
// from the sign and the running balance is reconstructed from the printed
// opening balance.
func parseHistory(pages []pdfdoc.Page) (BankInfo, []Transaction, historySummary) {
	info, summary := parseHistoryHeader(pages)
	transactions := parseHistoryTransactions(pages)

	opening := 0.0
	if summary.hasOpening {
		opening = summary.opening
	}
	running := opening
	for index := range transactions {
		transaction := &transactions[index]
		if transaction.DebitAmount > 0 {
			running -= transaction.DebitAmount
		} else {
			running += transaction.CreditAmount
		}
		transaction.RunningBalance = running
	}
	return info, transactions, summary
}

// parseHistoryHeader reads the account block on the left and the balance
// summary on the right. The account name wraps onto the following row, so its
// value is collected until the next labelled row.
func parseHistoryHeader(pages []pdfdoc.Page) (BankInfo, historySummary) {
	info := BankInfo{}
	summary := historySummary{}
	if len(pages) == 0 {
		return info, summary
	}

	name := make([]string, 0, 4)
	collectName := false

	for _, row := range pages[0].Rows {
		if isHistoryTableHeader(row) {
			break
		}
		if info.ReportDate == nil && strings.Contains(row.Content, "|") {
			if date, ok := firstHistoryDate(row.Words, historyPostingColumn); ok {
				info.ReportDate = date
			}
		}

		label, values := historyHeaderParts(row.Words)
		right := historyRightValues(row.Words)
		if len(right) >= 2 {
			if value, err := parseHistoryAmount(right[len(right)-1]); err == nil {
				switch strings.ToLower(strings.Join(right[:len(right)-1], " ")) {
				case "opening balance":
					summary.opening, summary.hasOpening = value, true
				case "total debit":
					summary.totalDebit, summary.hasTotalDebit = math.Abs(value), true
				case "total credit":
					summary.totalCredit, summary.hasTotalCredit = value, true
				case "closing balance":
					summary.closing, summary.hasClosing = value, true
				}
			}
		}

		switch {
		case strings.HasPrefix(label, "Account Name"):
			collectName = true
			name = append(name, values...)
		case collectName && label == "" && len(values) > 0:
			name = append(name, values...)
		case strings.HasPrefix(label, "Account No"):
			collectName = false
			if value := strings.Join(values, " "); value != "" {
				info.AccountNumber = &value
			}
		case label == "Currency":
			collectName = false
			if value := strings.Join(values, " "); value != "" {
				info.Currency = &value
			}
		case label == "Period":
			collectName = false
			if value := strings.Join(values, " "); value != "" {
				info.Periode = &value
			}
		default:
			if label != "" {
				collectName = false
			}
		}
	}

	if len(name) > 0 {
		value := strings.Join(name, " ")
		info.CustomerName = &value
	}
	return info, summary
}

// historyHeaderParts separates the label column from the value column. The
// labels start at x=24 and the values at x=142.
func historyHeaderParts(words []pdfdoc.Word) (string, []string) {
	labels := make([]string, 0, 4)
	values := make([]string, 0, 4)
	for _, word := range words {
		switch {
		case word.X1 <= 140:
			labels = append(labels, word.Text)
		case word.X0 >= 142 && word.X1 <= 300:
			values = append(values, word.Text)
		}
	}
	return strings.Join(labels, " "), values
}

// historyRightValues are the summary labels and their amount. The amount is
// right-aligned at x=571.
func historyRightValues(words []pdfdoc.Word) []string {
	values := make([]string, 0, 4)
	for _, word := range words {
		if word.X0 >= 300 {
			values = append(values, word.Text)
		}
	}
	return values
}

// parseHistoryTransactions walks the table. A dated row starts a transaction;
// every later row with text in the description column continues it.
func parseHistoryTransactions(pages []pdfdoc.Page) []Transaction {
	found := make([]Transaction, 0, 64)
	var current *Transaction

	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if isHistoryTableHeader(row) {
				afterHeader = true
				continue
			}
			if !afterHeader {
				continue
			}

			_, date, consumed, ok := firstHistoryDateIndex(row.Words, 0, historyPostingColumn)
			if !ok {
				if current != nil {
					appendHistoryDescription(current, row.Words)
				}
				continue
			}

			transaction := Transaction{TransactionDate: date}
			if _, valueDate, _, found := firstHistoryDateIndex(
				row.Words,
				consumed,
				historyValueColumn,
			); found {
				transaction.ValutaDate = valueDate
			}

			if amount, negative, ok := historyAmount(row.Words); ok {
				if negative {
					transaction.DebitAmount = amount
				} else {
					transaction.CreditAmount = amount
				}
			}
			appendHistoryDescription(&transaction, row.Words)

			found = append(found, transaction)
			current = &found[len(found)-1]
		}
	}
	return found
}

// isHistoryTableHeader recognises the row that opens the table. The header is
// reprinted on every continuation page.
func isHistoryTableHeader(row pdfdoc.Row) bool {
	content := row.Content
	return strings.Contains(content, "Transaction") &&
		strings.Contains(content, "Description") &&
		strings.Contains(content, "Amount")
}

// firstHistoryDate reads one named-month date and returns the parsed value.
func firstHistoryDate(words []pdfdoc.Word, column stmt.Column) (*string, bool) {
	_, date, _, ok := firstHistoryDateIndex(words, 0, column)
	return date, ok
}

// firstHistoryDateIndex reads one named-month date and returns where it started
// and where it ended, so the value date can be found after the posting date.
func firstHistoryDateIndex(
	words []pdfdoc.Word,
	from int,
	column stmt.Column,
) (int, *string, int, bool) {
	for index := from; index+2 < len(words); index++ {
		if !column.InPosition(words[index].X0) || !historyDayRegex.MatchString(words[index].Text) {
			continue
		}
		day, err := strconv.Atoi(words[index].Text)
		if err != nil {
			continue
		}
		month, exists := historyMonths[strings.ToUpper(words[index+1].Text)]
		if !exists {
			continue
		}
		year, err := strconv.Atoi(words[index+2].Text)
		if err != nil || year < 2000 || year > 2100 {
			continue
		}
		if day < 1 || day > 31 {
			continue
		}
		formatted := formatHistoryDate(year, month, day)
		return index, &formatted, index + 3, true
	}
	return 0, nil, from, false
}

// formatHistoryDate matches the timestamp shape the rest of the statement
// slices emit.
func formatHistoryDate(year, month, day int) string {
	return strconv.Itoa(year) + "-" + pad2(month) + "-" + pad2(day) + "T00:00:00"
}

func pad2(value int) string {
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}

// historyAmount reads the signed amount printed against the right edge. A debit
// is printed with a separate minus sign to the left of the number.
func historyAmount(words []pdfdoc.Word) (float64, bool, bool) {
	for index := len(words) - 1; index >= 0; index-- {
		word := words[index]
		if word.X0 < 500 || math.Abs(word.X1-historyAmountEdge) > 2.5 {
			continue
		}
		value, err := parseHistoryAmount(word.Text)
		if err != nil {
			continue
		}
		negative := value < 0
		if negative {
			value = -value
		}
		if index > 0 {
			previous := words[index-1]
			text := strings.TrimSpace(previous.Text)
			// The description and reference columns print their own "-" for an
			// empty cell. Only a minus immediately left of the amount is a sign:
			// on the 17 Oct 2026 credit the description dash sits 41 points away
			// from 50,000,000.00 and must not turn it into a debit.
			if text == "-" || text == "\u2212" || text == "\u2013" {
				if word.X0-previous.X1 <= 6 {
					negative = true
				}
			}
		}
		return value, negative, true
	}
	return 0, false, false
}

// parseHistoryAmount reads the English-formatted amounts this export prints:
// comma thousands and dot decimal, the opposite of the Rekening Koran.
func parseHistoryAmount(text string) (float64, error) {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" {
		return 0, errors.New("permata: empty amount")
	}
	if strings.HasPrefix(cleaned, "(") && strings.HasSuffix(cleaned, ")") {
		cleaned = "-" + cleaned[1:len(cleaned)-1]
	}
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, "\u2212", "-")
	cleaned = strings.ReplaceAll(cleaned, "\u2013", "-")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("permata: cannot parse amount %q", text)
	}
	return value, nil
}

// appendHistoryDescription adds the printed description words, in reading
// order, to the transaction. Reference-column values and the amount are not
// part of the description; a bare "-" is a printed empty cell.
func appendHistoryDescription(transaction *Transaction, words []pdfdoc.Word) {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		text := strings.TrimSpace(word.Text)
		if text == "" || text == "-" {
			continue
		}
		if historyDescription.InPosition(word.X0) {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return
	}
	if transaction.Description != "" {
		transaction.Description += " "
	}
	transaction.Description += strings.Join(parts, " ")
}
