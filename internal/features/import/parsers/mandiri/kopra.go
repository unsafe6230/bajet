package mandiri

import (
	"regexp"
	"strconv"
	"strings"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/stmt"
)

// Kopra columns. The tolerance is ±8, wider than the other templates, because
// Kopra is printed through a different generator that places the columns a few
// points apart from export to export.
var (
	kopraDebit   = stmt.Column{Start: 320, End: 385, Tolerance: 8}
	kopraCredit  = stmt.Column{Start: 410, End: 470, Tolerance: 8}
	kopraBalance = stmt.Column{Start: 500, End: 545, Tolerance: 8}
	kopraDate    = stmt.Column{Start: 34, End: 61, Tolerance: 8}
	kopraTime    = stmt.Column{Start: 34, End: 100, Tolerance: 8}
	kopraDesc    = stmt.Column{Start: 115, End: 290}
)

var kopraAmountRegex = regexp.MustCompile(`^[\d,]+\.\d{2}$`)

var kopraTimeRegex = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)

// kopraNoise are the running headers and footers of the Kopra template. A row
// carrying one of them ends the description of the transaction above it.
var kopraNoise = []string{
	"account statement", "created", "account statement summary",
	"account no.", "period currency branch", "opening balance",
	"closing balance", "posting date remark", "for further questions",
	"kopra by mandiri help center", "page", "no. of debit",
	"no. of credit", "total amount debited", "total amount credited",
}

var kopraAccountRow = regexp.MustCompile(`^(\d{10,})\s+`)

// kopraPeriode reads "01 Jan 2026 - 31 Jan 2026" plus the currency and branch
// printed on the same line.
var kopraPeriode = regexp.MustCompile(`(\d{1,2}\s+\w+\s+\d{4}\s*-\s*\d{1,2}\s+\w+\s+\d{4})`)

// parseKopra reads the "Kopra by Mandiri" template: one amount per row, either
// in the debit or in the credit column, with the date, time and description on
// the rows above it.
func parseKopra(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	return parseKopraInfo(pages), parseKopraTransactions(pages)
}

func parseKopraInfo(pages []pdfdoc.Page) BankInfo {
	var info BankInfo
	if len(pages) == 0 {
		return info
	}
	rows := pages[0].Rows

	// Account number and holder sit on one row; the name occupies its own
	// column, so it has to be read from the coordinates rather than the text.
	for _, row := range rows {
		if kopraTableHeader(row) {
			break
		}
		match := kopraAccountRow.FindStringSubmatch(strings.TrimSpace(row.Content))
		if match == nil {
			continue
		}
		account := match[1]
		info.AccountNumber = &account
		if name := strings.TrimSpace(
			joinWords(wordsInColumn(row.Words, stmt.Column{Start: 200, End: 310})),
		); name != "" {
			info.CustomerName = &name
		}
		break
	}

	for i, row := range rows {
		trimmed := strings.TrimSpace(row.Content)
		if !strings.HasPrefix(trimmed, "Period") {
			continue
		}
		if i+1 >= len(rows) {
			break
		}
		line := strings.TrimSpace(rows[i+1].Content)
		location := kopraPeriode.FindStringIndex(line)
		if location == nil {
			break
		}
		periode := line[location[0]:location[1]]
		info.Periode = &periode
		remainder := strings.TrimSpace(line[location[1]:])
		if fields := strings.Fields(remainder); len(fields) > 0 {
			currency := fields[0]
			info.Currency = &currency
			if len(fields) > 1 {
				branch := strings.Join(fields[1:], " ")
				info.Branch = &branch
			}
		}
		break
	}
	return info
}

func parseKopraTransactions(pages []pdfdoc.Page) []Transaction {
	var all []Transaction
	for _, page := range pages {
		all = append(all, kopraPageTransactions(page.Rows)...)
	}
	return all
}

func kopraPageTransactions(rows []pdfdoc.Row) []Transaction {
	afterHeader := false
	amountRows := make([]int, 0, len(rows))
	for index, row := range rows {
		if !afterHeader {
			if kopraTableHeader(row) {
				afterHeader = true
			}
			continue
		}
		if kopraAmountRow(row.Words) {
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
		debit, credit, balance := kopraAmounts(rows[amountIndex].Words)
		isCredit := credit > 0
		amount := debit
		if isCredit {
			amount = credit
		}

		var (
			date  *string
			parts []string
		)
		// Walk back to the previous amount row: the date, the time and every
		// description line of this transaction live between the two.
		for index := amountIndex - 1; index > previous; index-- {
			row := rows[index]
			if kopraTimeRow(row.Words) {
				continue
			}
			if kopraTableHeader(row) || kopraNoiseRow(row) {
				break
			}
			if date == nil {
				if parsed, ok := kopraDateRow(row.Words); ok {
					value := parsed
					date = &value
				}
			}
			if text := description(row.Words, kopraDesc); text != "" {
				parts = append([]string{text}, parts...)
			}
		}
		if text := description(rows[amountIndex].Words, kopraDesc); text != "" {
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

func kopraTableHeader(row pdfdoc.Row) bool {
	content := strings.ToLower(row.Content)
	return strings.Contains(content, "posting date") && strings.Contains(content, "remark")
}

func kopraNoiseRow(row pdfdoc.Row) bool {
	content := strings.ToLower(strings.TrimSpace(row.Content))
	if content == "" {
		return true
	}
	for _, phrase := range kopraNoise {
		if strings.Contains(content, phrase) {
			return true
		}
	}
	return false
}

// kopraDateRow reads the "05 Jan 2026" triplet that sits in the date column.
func kopraDateRow(words []pdfdoc.Word) (string, bool) {
	triplet := wordsInColumn(words, kopraDate)
	if len(triplet) < 3 {
		return "", false
	}
	day, err := strconv.Atoi(strings.TrimRight(triplet[0].Text, ","))
	if err != nil {
		return "", false
	}
	month, ok := monthNumber(strings.TrimRight(triplet[1].Text, ","))
	if !ok {
		return "", false
	}
	year, err := strconv.Atoi(strings.TrimRight(triplet[2].Text, ","))
	if err != nil {
		return "", false
	}
	if day < 1 || day > 31 || year < 1900 || year > 2200 {
		return "", false
	}
	return formatDate(year, month, day), true
}

func kopraTimeRow(words []pdfdoc.Word) bool {
	for _, word := range wordsInColumn(words, kopraTime) {
		if kopraTimeRegex.MatchString(word.Text) {
			return true
		}
	}
	return false
}

// kopraAmountRow reports whether the row carries both a movement and a balance.
func kopraAmountRow(words []pdfdoc.Word) bool {
	var hasBalance, hasMovement bool
	for _, word := range words {
		if !kopraAmountRegex.MatchString(word.Text) {
			continue
		}
		switch {
		case kopraBalance.InPosition(word.X0):
			hasBalance = true
		case kopraDebit.InPosition(word.X0), kopraCredit.InPosition(word.X0):
			hasMovement = true
		}
	}
	return hasBalance && hasMovement
}

func kopraAmounts(words []pdfdoc.Word) (debit, credit, balance float64) {
	for _, word := range words {
		if !kopraAmountRegex.MatchString(word.Text) {
			continue
		}
		switch {
		case kopraBalance.InPosition(word.X0):
			balance = parseThousands(word.Text)
		case kopraDebit.InPosition(word.X0):
			debit = parseThousands(word.Text)
		case kopraCredit.InPosition(word.X0):
			credit = parseThousands(word.Text)
		}
	}
	return debit, credit, balance
}
