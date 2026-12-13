package mandiri

import (
	"regexp"
	"strconv"
	"strings"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/stmt"
)

// Consolidated columns. Each transaction here is one self-contained row:
// transaction date, value date, description, amount with a trailing "D" for
// debits, and the running balance.
var (
	consolidatedDate1     = stmt.Column{Start: 40, End: 60, Tolerance: 5}
	consolidatedDate2     = stmt.Column{Start: 90, End: 110, Tolerance: 5}
	consolidatedDesc      = stmt.Column{Start: 115, End: 450}
	consolidatedAmount    = stmt.Column{Start: 450, End: 495}
	consolidatedDebitMark = stmt.Column{Start: 510, End: 535}
	consolidatedBalance   = stmt.Column{Start: 570, End: 625}
	consolidatedBranch    = stmt.Column{Start: 225, End: 396}
)

var (
	consolidatedAmountRegex = regexp.MustCompile(`^[\d,]+\.\d{2}$`)
	consolidatedDateRegex   = regexp.MustCompile(`^\d{2}/\d{2}$`)
	consolidatedAccountRow  = regexp.MustCompile(`^(\d{3}-\d{2}-\d+-\d+)\s`)
	consolidatedPeriode     = regexp.MustCompile(`(?i)Periode\s*/\s*Period:\s*(.+)`)
	consolidatedPeriodeYear = regexp.MustCompile(`\d{1,2}/\d{1,2}/(\d{2,4})`)
)

// consolidatedNoise are the running headers and footers of the consolidated
// template, which are skipped rather than ending the scan.
var consolidatedNoise = []string{
	"rekening koran", "statement of account", "ringkasan", "hubungi kami",
	"contact us", "call center", "mandiri call", "email", "website",
	"tabungan / savings", "no. rekening", "account number", "tanggal tanggal",
	"transaksi valuta", "transaction valuta", "date date", "rincian transaksi",
	"saldo awal / previous balance", "mutasi kredit", "mutasi debit",
	"saldo akhir", "hal page", "p age", "informasi", "berizin dan diawasi",
	"penjamin simpanan",
}

// parseConsolidatedInfo reads the period, the holder, the account number and
// the branch. The period line is followed by the holder name, which is why the
// two are read together.
func parseConsolidatedInfo(pages []pdfdoc.Page) BankInfo {
	info := BankInfo{Currency: stringPointer("IDR")}
	if len(pages) == 0 {
		return info
	}

	rows := pages[0].Rows
	for index, row := range rows {
		match := consolidatedPeriode.FindStringSubmatch(row.Content)
		if match == nil {
			continue
		}
		periode := strings.TrimSpace(match[1])
		info.Periode = &periode
		if index+1 < len(rows) {
			if name := strings.TrimSpace(rows[index+1].Content); name != "" {
				info.CustomerName = &name
			}
		}
		break
	}

	// Only the per-account table that precedes the transactions carries the
	// account number with its branch; the summary table on page 2 repeats the
	// number with different columns and has to be skipped.
	for _, page := range pages {
		hasTable := false
		for _, row := range page.Rows {
			if consolidatedTableHeader(row) {
				hasTable = true
				break
			}
		}
		if !hasTable {
			continue
		}
		for _, row := range page.Rows {
			match := consolidatedAccountRow.FindStringSubmatch(strings.TrimSpace(row.Content))
			if match == nil {
				continue
			}
			account := match[1]
			info.AccountNumber = &account
			if branch := strings.TrimSpace(
				joinWords(wordsInColumn(row.Words, consolidatedBranch)),
			); branch != "" {
				info.Branch = &branch
			}
			return info
		}
	}
	return info
}

// clockYear resolves the year the consolidated template omits: it prints
// "DD/MM" only, so the period supplies the year and the clock is the last
// resort.
func (p Parser) clockYear(periode *string) int {
	if periode != nil {
		if match := consolidatedPeriodeYear.FindStringSubmatch(*periode); match != nil {
			year, err := strconv.Atoi(match[1])
			if err == nil {
				if year < 100 {
					return 2000 + year
				}
				return year
			}
		}
	}
	if p.Clock == nil {
		return clock.Wall().Now().Year()
	}
	return p.Clock.Now().Year()
}

func parseConsolidated(pages []pdfdoc.Page, year int) []Transaction {
	var all []Transaction
	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if !afterHeader {
				if consolidatedTableHeader(row) {
					afterHeader = true
				}
				continue
			}
			if consolidatedNoiseRow(row) {
				continue
			}
			if transaction, ok := consolidatedTransaction(row, year); ok {
				all = append(all, transaction)
			}
		}
	}
	return all
}

func consolidatedTransaction(row pdfdoc.Row, year int) (Transaction, bool) {
	var date *string
	for _, word := range wordsInColumn(row.Words, consolidatedDate1) {
		if !consolidatedDateRegex.MatchString(word.Text) {
			continue
		}
		if parsed, ok := consolidatedShortDate(word.Text, year); ok {
			value := parsed
			date = &value
		}
		break
	}

	// A row without the value date is the opening balance or a fragment.
	hasValueDate := false
	for _, word := range wordsInColumn(row.Words, consolidatedDate2) {
		if consolidatedDateRegex.MatchString(word.Text) {
			hasValueDate = true
			break
		}
	}
	if date == nil || !hasValueDate {
		return Transaction{}, false
	}

	var (
		amountText  string
		balanceText string
		isDebit     bool
	)
	for _, word := range row.Words {
		switch {
		case consolidatedAmount.InPosition(word.X0) && consolidatedAmountRegex.MatchString(word.Text):
			amountText = word.Text
		case consolidatedBalance.InPosition(word.X0) && consolidatedAmountRegex.MatchString(word.Text):
			balanceText = word.Text
		case consolidatedDebitMark.InPosition(word.X0) && word.Text == "D":
			isDebit = true
		}
	}
	if amountText == "" || balanceText == "" {
		return Transaction{}, false
	}

	return Transaction{
		TransactionDate: date,
		Description:     description(row.Words, consolidatedDesc),
		Amount:          parseThousands(amountText),
		IsCredit:        !isDebit,
		RunningBalance:  parseThousands(balanceText),
	}, true
}

// consolidatedShortDate reads "05/01" and rejects a day that does not exist in
// the month, which is where Go's normalising time.Date would silently invent a
// date instead.
func consolidatedShortDate(text string, year int) (string, bool) {
	parts := strings.SplitN(text, "/", 2)
	if len(parts) != 2 {
		return "", false
	}
	day, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", false
	}
	month, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", false
	}
	if day < 1 || day > 31 || month < 1 || month > 12 {
		return "", false
	}
	value := timeDate(year, month, day)
	if value.Day() != day || int(value.Month()) != month {
		return "", false
	}
	return value.Format("2006-01-02T15:04:05"), true
}

func consolidatedTableHeader(row pdfdoc.Row) bool {
	content := strings.ToLower(row.Content)
	return strings.Contains(content, "rincian transaksi") &&
		strings.Contains(content, "debit") &&
		strings.Contains(content, "kredit") &&
		strings.Contains(content, "saldo")
}

func consolidatedNoiseRow(row pdfdoc.Row) bool {
	content := strings.ToLower(strings.TrimSpace(row.Content))
	if content == "" {
		return true
	}
	for _, phrase := range consolidatedNoise {
		if strings.Contains(content, phrase) {
			return true
		}
	}
	return false
}

func stringPointer(value string) *string { return &value }
