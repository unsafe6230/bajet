package cimb

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

var (
	dateColumn        = stmt.Column{Start: 20, End: 80}
	descriptionColumn = stmt.Column{Start: 95, End: 295}
	debitColumn       = stmt.Column{Start: 300, End: 390}
	creditColumn      = stmt.Column{Start: 395, End: 485}
	balanceColumn     = stmt.Column{Start: 490, End: 550}
	summaryColumn     = stmt.Column{Start: 330, End: 530}
)

const monthAbbreviations = "JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC"

var (
	periodeRegex = regexp.MustCompile(
		`(?i).*periode\s*:\s*(\d{2})\s*(` + monthAbbreviations + `)\s*(\d{4}).*`,
	)
	accountRegex  = regexp.MustCompile(`(?i).*no\.?\s*rekening\s*:\s*(\d*).*`)
	productRegex  = regexp.MustCompile(`(?i).*jenis\s+produk\s*:\s*([\w\d\s]+).*`)
	nameRegex     = regexp.MustCompile(`(?i).*nama\s*:\s*([\w\d\s]+).*`)
	currencyRegex = regexp.MustCompile(
		`(?i).*mata\s+uang\s*:\s*([\w]+).*`,
	)
	// The footer repeats the totals the client checks; when it is present the
	// service prefers it over the sum of the rows, so the parser has to report
	// it separately.
	footerRegex = regexp.MustCompile(
		`(?i)(Saldo Awal|Total Kredit|Total Debit|Saldo Akhir)\s+IDR\s+([\d,]+\.\d{2})`,
	)
	threeWordDateRegex = regexp.MustCompile(
		`(?i)^(\d{1,2})\s+(` + monthAbbreviations + `)\s+(\d{4})$`,
	)
)

var footerKeys = map[string]string{
	"saldo awal":   "opening_balance",
	"total kredit": "total_credit_amount",
	"total debit":  "total_debit_amount",
	"saldo akhir":  "closing_balance",
}

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("cimb: source returned no layout")

// Parser implements scanpipe.Direct.
type Parser struct{}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, transactions, summary, err := parseDocument(text.Layout.Pages)
	if err != nil {
		return nil, err
	}

	credits := make([]float64, 0, len(transactions))
	debits := make([]float64, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.CreditAmount > 0 {
			credits = append(credits, transaction.CreditAmount)
		}
		if transaction.DebitAmount > 0 {
			debits = append(debits, transaction.DebitAmount)
		}
	}

	statement := Statement{
		Info:              info,
		Transactions:      transactions,
		TransactionCount:  len(transactions),
		TotalCredit:       len(credits),
		TotalDebit:        len(debits),
		TotalCreditAmount: stmt.SumCompensated(credits),
		TotalDebitAmount:  stmt.SumCompensated(debits),
	}
	if len(transactions) > 0 {
		statement.OpeningBalance = transactions[0].RunningBalance
		statement.ClosingBalance = transactions[len(transactions)-1].RunningBalance
	}
	// The printed footer wins over the arithmetic, exactly as in the legacy
	// service: it is the number the customer sees on the statement.
	if value, ok := summary["opening_balance"]; ok {
		statement.OpeningBalance = value
	}
	if value, ok := summary["closing_balance"]; ok {
		statement.ClosingBalance = value
	}
	if value, ok := summary["total_credit_amount"]; ok {
		statement.TotalCreditAmount = value
	}
	if value, ok := summary["total_debit_amount"]; ok {
		statement.TotalDebitAmount = value
	}
	return statement, nil
}

func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction, map[string]float64, error) {
	info := BankInfo{}
	summary := map[string]float64{}
	found := make([]*Transaction, 0, 64)
	var current *Transaction
	afterHeader := false

	for pageIndex, page := range pages {
		stop := false
		for _, row := range page.Rows {
			if afterHeader {
				if match := footerRegex.FindStringSubmatch(
					strings.TrimSpace(row.Content),
				); match != nil {
					key := footerKeys[strings.ToLower(strings.TrimSpace(match[1]))]
					if key != "" {
						if value, ok := parseAmount(match[2]); ok {
							summary[key] = value
						}
						if key == "closing_balance" {
							stop = true
							break
						}
					}
					continue
				}

				isNew, next, halt := ingest(current, row.Words)
				if isNew && next != nil {
					found = append(found, next)
				}
				current = next
				if halt {
					stop = true
					break
				}
				continue
			}

			if pageIndex == 0 {
				parseHeader(row.Content, &info)
			}
			// The table header is recognised by five labels sitting in the five
			// columns in order. The legacy loop counted them across the row.
			count := 0
			for wordIndex, word := range row.Words {
				text := strings.ToUpper(word.Text)
				switch {
				case strings.Contains(text, "TANGGAL") && wordIndex == 0:
					count++
				case (strings.Contains(text, "KETERANGAN") || strings.Contains(text, "DESKRIPSI")) && wordIndex == 1:
					count++
				case (strings.Contains(text, "DEBET") || strings.Contains(text, "DEBIT")) && wordIndex == 2:
					count++
				case strings.Contains(text, "KREDIT") && wordIndex == 3:
					count++
				case strings.Contains(text, "SALDO") && wordIndex == 4:
					count++
				}
				if count == 5 {
					afterHeader = true
					break
				}
			}
		}
		if stop {
			break
		}
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions, summary, nil
}

// parseHeader reads the labelled header lines. The legacy parser called this
// once per word on page 1; because every field is only assigned while it is
// still nil, once per row is equivalent.
func parseHeader(content string, info *BankInfo) {
	if info.Product == nil {
		if match := productRegex.FindStringSubmatch(content); match != nil {
			value := strings.TrimSpace(match[1])
			info.Product = &value
		}
	}
	if info.AccountNumber == nil {
		if match := accountRegex.FindStringSubmatch(content); match != nil {
			value := match[1]
			info.AccountNumber = &value
		}
	}
	if info.CustomerName == nil {
		if match := nameRegex.FindStringSubmatch(content); match != nil {
			value := strings.TrimSpace(match[1])
			info.CustomerName = &value
		}
	}
	if info.Currency == nil {
		if match := currencyRegex.FindStringSubmatch(content); match != nil {
			value := match[1]
			info.Currency = &value
		}
	}
	if info.Periode == nil {
		if match := periodeRegex.FindStringSubmatch(content); match != nil {
			value := match[1] + " " + match[2] + " " + match[3]
			info.Periode = &value
		}
	}
}

func ingest(previous *Transaction, words []pdfdoc.Word) (bool, *Transaction, bool) {
	if len(words) < 2 {
		if previous != nil {
			readSupplementary(previous, words)
		}
		return false, previous, false
	}

	first := words[0]
	consumed := 1
	date := parseDate(first.Text)
	hasDate := date != nil && dateColumn.InPosition(first.X0)

	if !hasDate && len(words) >= 3 {
		joined := words[0].Text + " " + words[1].Text + " " + words[2].Text
		if match := threeWordDateRegex.FindStringSubmatch(
			joined,
		); match != nil &&
			dateColumn.InPosition(first.X0) {
			if parsed := parseThreeWordDate(match[1], match[2], match[3]); parsed != nil {
				date = parsed
				hasDate = true
				consumed = 3
			}
		}
	}

	if !hasDate {
		if previous != nil {
			readSupplementary(previous, words)
		}
		return false, previous, false
	}

	remaining := words[consumed:]
	transaction := &Transaction{TransactionDate: date}

	// The running balance is the last word on the line, verified by position
	// before it is trusted.
	if len(remaining) > 0 {
		last := remaining[len(remaining)-1]
		if value, ok := parseAmount(last.Text); ok && balanceColumn.InPosition(last.X0) {
			transaction.RunningBalance = value
			remaining = remaining[:len(remaining)-1]
		}
	}

	halt := readSupplementary(transaction, remaining)
	return true, transaction, halt
}

func readSupplementary(transaction *Transaction, words []pdfdoc.Word) bool {
	for index, word := range words {
		// "SALDO AWAL" in the summary column marks the start of the footer.
		if index == 0 && strings.Contains(word.Text, "SALDO AWAL") &&
			summaryColumn.InPosition(word.X0) {
			return true
		}
		if descriptionColumn.InPosition(word.X0) {
			if transaction.Description == "" {
				transaction.Description = word.Text
			} else {
				transaction.Description += "\n" + word.Text
			}
		}
		if debitColumn.InPosition(word.X0) {
			if value, ok := parseAmount(word.Text); ok {
				transaction.DebitAmount = math.Abs(value)
			}
		}
		if creditColumn.InPosition(word.X0) {
			if value, ok := parseAmount(word.Text); ok {
				transaction.CreditAmount = value
			}
		}
	}
	return false
}

func parseDate(text string) *string {
	parsed, err := time.Parse("02/01/2006", text)
	if err != nil {
		return nil
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted
}

func parseThreeWordDate(day, month, year string) *string {
	parsed, err := time.Parse("02 Jan 2006", fmt.Sprintf("%s %s %s", day, month, year))
	if err != nil {
		return nil
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted
}

// parseAmount removes the thousand separator: CIMB prints "119,769,841.91".
func parseAmount(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
