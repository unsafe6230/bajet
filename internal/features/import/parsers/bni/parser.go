package bni

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// ErrNoLayout means the sidecar returned plain text where the parser needs
// words with coordinates.
var ErrNoLayout = errors.New("bni: statement needs the PDF layout")

// ErrNoTables means a corporate statement arrived without its table grid.
var ErrNoTables = errors.New("bni: corporate statement needs the table extraction")

// Parser implements scanpipe.Parser and scanpipe.Direct.
type Parser struct{}

var (
	periodeRegex = regexp.MustCompile(`(?i)(\d\d?\s*-+\s*\d\d?\s*\w+\s*\d{4})`)
	productAccnt = regexp.MustCompile(`(?i)(\w+)\s*-\s*(\d{10})`)

	corporateAccountLine = regexp.MustCompile(`^(.*?)\s+(\d{6,})\s*/\s*.*?\((\w+)\)\s*$`)
	corporatePeriode     = regexp.MustCompile(`(?i)(\d\d?-\w+-\d\d\s*-+\s*\d\d?-\w+-\d\d)`)
	corporateDateTime    = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}\s+\d{2}\.\d{2}\.\d{2}$`)
	corporateAmount      = regexp.MustCompile(`^-?[\d,]+\.\d{2}$`)
	corporateJournal     = regexp.MustCompile(`^\d+$`)

	inquiryDate   = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
	inquiryTime   = regexp.MustCompile(`^\d{2}\.\d{2}\.\d{2}$`)
	inquiryAccnt  = regexp.MustCompile(`^(\d{6,})\s*/\s*(.*?)\s+\(\s*([A-Z]{3})\s*\)$`)
	inquiryPeriod = regexp.MustCompile(`(?i)(\d{2}-[A-Za-z]{3}-\d{4}).*?(\d{2}-[A-Za-z]{3}-\d{4})`)
	inquiryAmount = regexp.MustCompile(`^[\d,]+\.\d{2}$`)

	// The retail header block is placed by coordinates, not by a table.
	currencyRow     = stmt.Band{Start: 120, End: 135}
	branchRow       = stmt.Band{Start: 120, End: 135}
	customerNameRow = stmt.Band{Start: 100, End: 120}
	customerAddrRow = stmt.Band{Start: 120, End: 150}

	monthWords = map[string]bool{
		"jan": true, "feb": true, "mar": true, "apr": true, "may": true, "jun": true,
		"jul": true, "aug": true, "sep": true, "oct": true, "nov": true, "dec": true,
	}

	footerKeywords = []string{
		"saldo akhir", "saldo awal", "total pemasukan", "total pengeluaran",
		"batas akhir halaman", "peserta penjaminan", "otoritas jasa keuangan",
		"apabila terdapat kesalahan",
	}
	corporateFooterKeywords = []string{
		"ledger balance", "ending balance", "total debet", "total credit", "posting date",
	}

	nameExcludes     = []string{"Kantor", "Cabang:", "Mata", "Uang:", "TAPLUS", "-"}
	addressExcludes  = []string{"Kantor", "Cabang:", "•", "Mata", "Uang:", "IDR"}
	branchExcludes   = []string{"•", "Mata", "Uang:", "IDR", "Kantor"}
	timezoneSuffixes = []string{"WIB", "WITA", "WIT"}
)

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}

	var info BankInfo
	var transactions []Transaction

	switch {
	case hasTransactionInquiryHeader(text.Layout.Pages):
		info, transactions = parseTransactionInquiry(text.Layout.Pages)
	case hasCorporateHeader(text.Layout.Pages):
		if text.Tables == nil {
			return nil, ErrNoTables
		}
		info, transactions = parseCorporate(text.Layout.Pages, text.Tables.Pages)
	default:
		info, transactions = parseRetail(text.Layout.Pages)
	}

	// A transaction without a date is a fragment of the template, not a record.
	kept := make([]Transaction, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.TransactionDate != nil {
			kept = append(kept, transaction)
		}
	}

	statement := Statement{
		Info:             info,
		TransactionCount: len(kept),
		Transactions:     kept,
	}
	if len(kept) > 0 {
		first := kept[0]
		opening := first.RunningBalance
		if first.IsCredit {
			opening -= first.Amount
		} else {
			opening += first.Amount
		}
		statement.OpeningBalance = opening
		statement.ClosingBalance = kept[len(kept)-1].RunningBalance
	}

	credits := make([]float64, 0, len(kept))
	debits := make([]float64, 0, len(kept))
	for _, transaction := range kept {
		if transaction.IsCredit {
			statement.TotalCredit++
			credits = append(credits, transaction.Amount)
			continue
		}
		statement.TotalDebit++
		debits = append(debits, transaction.Amount)
	}
	statement.TotalCreditAmount = stmt.SumCompensated(credits)
	statement.TotalDebitAmount = stmt.SumCompensated(debits)
	return statement, nil
}

// ---------------------------------------------------------------------------
// retail template
// ---------------------------------------------------------------------------

func isRetailHeaderRow(row pdfdoc.Row) bool {
	var tanggal, rincian, nominal, saldo bool
	for _, word := range row.Words {
		text := strings.ToLower(word.Text)
		if strings.Contains(text, "tanggal") {
			tanggal = true
		}
		if strings.Contains(text, "rincian") {
			rincian = true
		}
		if strings.Contains(text, "nominal") {
			nominal = true
		}
		if strings.Contains(text, "saldo") {
			saldo = true
		}
	}
	return tanggal && rincian && nominal && saldo
}

func isDayWord(word pdfdoc.Word) bool {
	value, err := strconv.Atoi(word.Text)
	return err == nil && value >= 1 && value <= 31
}

func isMonthWord(word pdfdoc.Word) bool {
	return monthWords[strings.ToLower(word.Text)]
}

func isYearWord(word pdfdoc.Word) bool {
	if len(word.Text) != 4 {
		return false
	}
	_, err := strconv.Atoi(word.Text)
	return err == nil
}

// looksLikeAmount is the legacy test: digits once thousands separators and a
// sign are removed. It deliberately rejects a decimal point.
func looksLikeAmount(word pdfdoc.Word) bool {
	text := strings.NewReplacer(",", "", "+", "", "-", "").Replace(word.Text)
	if text == "" {
		return false
	}
	for _, character := range text {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func parseRetail(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	info := BankInfo{}
	found := make([]*Transaction, 0, 64)
	var pending *Transaction

	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if !afterHeader {
				if isRetailHeaderRow(row) {
					afterHeader = true
					continue
				}
				if page.Page == 1 {
					info = infoFromRow(row, info)
				}
				continue
			}
			pending = ingestRetailRow(&found, row, pending)
		}
	}
	if pending != nil {
		found = append(found, pending)
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions
}

// infoFromRow reads the retail header block, which is positioned by coordinates.
func infoFromRow(row pdfdoc.Row, info BankInfo) BankInfo {
	parts := make([]string, 0, len(row.Words))
	for _, word := range row.Words {
		parts = append(parts, word.Text)
	}
	rowText := strings.Join(parts, " ")
	rowTop := 0.0
	if len(row.Words) > 0 {
		rowTop = row.Words[0].Top
	}

	if info.Periode == nil && strings.Contains(strings.ToLower(rowText), "periode") {
		if match := periodeRegex.FindStringSubmatch(rowText); match != nil {
			value := match[1]
			info.Periode = &value
		}
	}

	if info.Product == nil && info.AccountNumber == nil {
		if match := productAccnt.FindStringSubmatch(rowText); match != nil {
			product, account := match[1], match[2]
			info.Product = &product
			info.AccountNumber = &account
		}
	}

	if info.Currency == nil {
		for _, word := range row.Words {
			if word.Text == "IDR" && currencyRow.InPosition(word.Top) {
				value := "IDR"
				info.Currency = &value
			}
		}
	}

	if info.Branch == nil && branchRow.InPosition(rowTop) {
		foundCabang := false
		for _, word := range row.Words {
			if word.Text == "Cabang:" {
				foundCabang = true
				continue
			}
			if foundCabang && !containsAny(word.Text, branchExcludes) {
				value := strings.TrimSpace(strings.ReplaceAll(word.Text, "•", ""))
				info.Branch = &value
				break
			}
		}
	}

	if info.CustomerName == nil && customerNameRow.InPosition(rowTop) {
		nameParts := make([]string, 0, 4)
		for _, word := range row.Words {
			if word.X0 >= 400 || containsAny(word.Text, nameExcludes) {
				continue
			}
			if isAccountNumber(word.Text) {
				continue
			}
			nameParts = append(nameParts, word.Text)
		}
		if len(nameParts) > 0 {
			value := strings.Join(nameParts, " ")
			info.CustomerName = &value
		}
	}

	if customerAddrRow.InPosition(rowTop) {
		addressParts := make([]string, 0, 6)
		for _, word := range row.Words {
			if word.X0 >= 400 || containsAny(word.Text, addressExcludes) {
				continue
			}
			addressParts = append(addressParts, word.Text)
		}
		if len(addressParts) > 0 {
			line := strings.Join(addressParts, " ")
			if info.CustomerAddress == nil {
				info.CustomerAddress = &line
			} else {
				joined := *info.CustomerAddress + "\n" + line
				info.CustomerAddress = &joined
			}
		}
	}

	return info
}

// ingestRetailRow returns the transaction that is still open: a date row closes
// the previous one, a continuation row edits it in place.
func ingestRetailRow(found *[]*Transaction, row pdfdoc.Row, pending *Transaction) *Transaction {
	words := row.Words
	if len(words) == 0 {
		return pending
	}

	lower := strings.ToLower(row.Content)
	if containsAny(lower, footerKeywords) {
		return pending
	}

	dateStart := -1
	dateParts := make([]string, 0, 3)
	for index, word := range words {
		if index+2 >= len(words) {
			break
		}
		if isDayWord(word) && isMonthWord(words[index+1]) && isYearWord(words[index+2]) {
			dateParts = []string{word.Text, words[index+1].Text, words[index+2].Text}
			dateStart = index
			break
		}
	}

	if dateStart >= 0 {
		if pending != nil {
			*found = append(*found, pending)
		}
		transaction := &Transaction{}
		if parsed, err := time.Parse("02 Jan 2006", strings.Join(dateParts, " ")); err == nil {
			value := parsed.Format("2006-01-02T15:04:05")
			transaction.TransactionDate = &value
		}

		description := make([]string, 0, 6)
		for index, word := range words {
			if index < dateStart+3 {
				continue
			}
			if word.X0 >= 390 {
				if looksLikeAmount(word) {
					text := strings.TrimSpace(strings.ReplaceAll(word.Text, ",", ""))
					if strings.HasPrefix(text, "+") {
						transaction.IsCredit = true
						text = text[1:]
					}
					if amount, err := strconv.ParseFloat(text, 64); err == nil {
						transaction.Amount = abs(amount)
					}
				}
				continue
			}
			if containsAny(word.Text, timezoneSuffixes) {
				continue
			}
			description = append(description, word.Text)
		}
		if len(description) > 0 {
			transaction.Description = strings.Join(description, " ")
		}
		return transaction
	}

	if pending == nil {
		return pending
	}

	hasAmount := false
	hasBalance := false
	for _, word := range words {
		if word.X0 < 380 || !looksLikeAmount(word) {
			continue
		}
		text := strings.TrimSpace(strings.ReplaceAll(word.Text, ",", ""))
		switch {
		case !hasAmount:
			if strings.HasPrefix(text, "+") {
				pending.IsCredit = true
				text = text[1:]
			}
			if amount, err := strconv.ParseFloat(text, 64); err == nil {
				pending.Amount = abs(amount)
			}
			hasAmount = true
		case !hasBalance:
			if balance, err := strconv.ParseFloat(text, 64); err == nil {
				pending.RunningBalance = balance
				hasBalance = true
			}
		}
	}
	if hasAmount {
		return pending
	}

	// A continuation row carries the time first, then the rest of the description.
	timeSeen := false
	extra := make([]string, 0, 6)
	for _, word := range words {
		text := word.Text
		if len(text) == 8 && text[2] == ':' && text[5] == ':' && strings.Contains(text, ":") {
			timeSeen = true
			continue
		}
		if timeSeen && !containsAny(text, timezoneSuffixes) {
			extra = append(extra, text)
		}
	}
	if timeSeen && len(extra) > 0 {
		joining := strings.Join(extra, " ")
		if pending.Description != "" {
			pending.Description += "\n" + joining
		} else {
			pending.Description = joining
		}
	}
	return pending
}

// ---------------------------------------------------------------------------
// corporate "Account Statement" template
// ---------------------------------------------------------------------------

func isCorporateHeaderRow(row pdfdoc.Row) bool {
	var posting, effective, journal, balance bool
	for _, word := range row.Words {
		text := strings.ToLower(word.Text)
		if strings.Contains(text, "posting") {
			posting = true
		}
		if strings.Contains(text, "effective") {
			effective = true
		}
		if strings.Contains(text, "journal") {
			journal = true
		}
		if strings.Contains(text, "balance") {
			balance = true
		}
	}
	return posting && effective && journal && balance
}

func hasCorporateHeader(pages []pdfdoc.Page) bool {
	for _, page := range pages {
		for _, row := range page.Rows {
			if isCorporateHeaderRow(row) {
				return true
			}
		}
	}
	return false
}

func parseCorporate(pages []pdfdoc.Page, tables []pdfdoc.TablePage) (BankInfo, []Transaction) {
	info := BankInfo{}
	if len(pages) > 0 {
		info = corporateInfo(pages[0].Rows)
	}

	found := make([]*Transaction, 0, 256)
	var pending *Transaction

	for _, page := range tables {
		for _, row := range page.Rows {
			if corporateFooterOrBlank(row) {
				continue
			}
			postingDate, amountText, balanceText, dbcr, description := corporateCells(row)

			if postingDate != "" {
				if pending != nil {
					found = append(found, pending)
				}
				pending = &Transaction{}
				if parsed, err := time.Parse(
					"02/01/2006",
					strings.Split(postingDate, " ")[0],
				); err == nil {
					value := parsed.Format("2006-01-02T15:04:05")
					pending.TransactionDate = &value
				}
				pending.Description = description
				pending.IsCredit = dbcr == "K"
				if amountText != "" {
					if amount, err := parseSigned(amountText); err == nil {
						pending.Amount = amount
					}
				}
				switch {
				case balanceText != "":
					if balance, err := parseSigned(balanceText); err == nil {
						pending.RunningBalance = balance
					}
				case len(found) > 0:
					previous := found[len(found)-1].RunningBalance
					if pending.IsCredit {
						pending.RunningBalance = previous + pending.Amount
					} else {
						pending.RunningBalance = previous - pending.Amount
					}
				}
				continue
			}

			if pending != nil && description != "" {
				pending.Description = strings.TrimSpace(pending.Description + " " + description)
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
	return info, transactions
}

// corporateInfo reads the header block above the corporate table on page 1.
func corporateInfo(rows []pdfdoc.Row) BankInfo {
	info := BankInfo{}
	address := make([]string, 0, 6)
	gathering := false

	for _, row := range rows {
		text := strings.TrimSpace(row.Content)
		if text == "" {
			continue
		}
		if isCorporateHeaderRow(row) {
			break
		}
		if text == "Account Information" || strings.HasPrefix(text, "ACCOUNT STATEMENT") {
			continue
		}

		if info.CustomerName == nil {
			if match := corporateAccountLine.FindStringSubmatch(text); match != nil {
				name, account, currency := strings.TrimSpace(match[1]), match[2], match[3]
				info.CustomerName = &name
				info.AccountNumber = &account
				info.Currency = &currency
				gathering = true
				continue
			}
		}

		if strings.HasPrefix(text, "Account No.") {
			continue
		}
		if strings.HasPrefix(text, "Account Type") {
			if parts := strings.SplitN(text, ":", 2); len(parts) == 2 {
				product := strings.TrimSpace(parts[1])
				info.Product = &product
			}
			continue
		}
		if strings.HasPrefix(text, "Period") {
			if match := corporatePeriode.FindStringSubmatch(text); match != nil {
				value := match[1]
				info.Periode = &value
			}
			continue
		}
		if strings.HasPrefix(text, "Page") {
			continue
		}
		if gathering {
			address = append(address, text)
		}
	}

	if len(address) > 0 {
		value := strings.Join(address, "\n")
		info.CustomerAddress = &value
	}
	return info
}

func corporateFooterOrBlank(cells pdfdoc.TableRow) bool {
	parts := make([]string, 0, len(cells))
	for _, cell := range cells {
		if cell == nil {
			continue
		}
		if value := strings.TrimSpace(*cell); value != "" {
			parts = append(parts, value)
		}
	}
	joined := strings.ToLower(strings.TrimSpace(strings.Join(parts, " ")))
	if joined == "" {
		return true
	}
	return containsAny(joined, corporateFooterKeywords)
}

// corporateCells classifies a table row by content instead of column index,
// because the wrapped cells do not keep a fixed order across templates.
func corporateCells(
	cells pdfdoc.TableRow,
) (postingDate, amount, balance, dbcr, description string) {
	journalSeen := false
	descriptions := make([]string, 0, 4)

	for _, cell := range cells {
		if cell == nil {
			continue
		}
		raw := *cell
		lines := make([]string, 0, 4)
		for _, line := range strings.Split(raw, "\n") {
			if trimmed := strings.TrimSpace(line); trimmed != "" {
				lines = append(lines, trimmed)
			}
		}
		text := strings.Join(strings.Fields(raw), " ")
		if text == "" {
			continue
		}

		if line := firstMatchLine(lines, corporateDateTime); line != "" {
			if postingDate == "" {
				postingDate = line
			}
			continue
		}

		if dbcr == "" {
			for _, line := range lines {
				if line == "K" || line == "D" {
					dbcr = line
					break
				}
			}
			if dbcr != "" {
				continue
			}
		}

		if line := firstMatchLine(lines, corporateAmount); line != "" {
			switch {
			case amount == "":
				amount = line
			case balance == "":
				balance = line
			}
			continue
		}

		if !journalSeen {
			if line := firstMatchLine(lines, corporateJournal); line != "" {
				journalSeen = true
				continue
			}
		}

		if journalSeen {
			descriptions = append(descriptions, text)
		}
	}

	return postingDate, amount, balance, dbcr, strings.Join(descriptions, " ")
}

func firstMatchLine(lines []string, pattern *regexp.Regexp) string {
	for _, line := range lines {
		if pattern.MatchString(line) {
			return line
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// A3 "Transaction Inquiry" template
// ---------------------------------------------------------------------------

func isInquiryHeaderRow(row pdfdoc.Row) bool {
	texts := make(map[string]struct{}, len(row.Words))
	for _, word := range row.Words {
		texts[strings.ToLower(word.Text)] = struct{}{}
	}
	for _, required := range []string{"post", "date", "branch", "description", "amount"} {
		if _, exists := texts[required]; !exists {
			return false
		}
	}
	_, hasBalance := texts["balance"]
	_, hasDBCR := texts["db/cr"]
	return hasBalance || hasDBCR
}

func hasTransactionInquiryHeader(pages []pdfdoc.Page) bool {
	for _, page := range pages {
		for _, row := range page.Rows {
			if isInquiryHeaderRow(row) {
				return true
			}
		}
	}
	return false
}

func parseTransactionInquiry(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	info := inquiryInfo(pages)
	found := make([]*Transaction, 0, 64)
	var pending *Transaction

	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if isInquiryHeaderRow(row) {
				afterHeader = true
				continue
			}
			if !afterHeader {
				continue
			}

			dateWord := inquiryDateWord(row)
			if dateWord != nil {
				if pending != nil {
					found = append(found, pending)
				}
				transaction := &Transaction{}
				if parsed, err := time.Parse("02/01/2006", dateWord.Text); err == nil {
					value := parsed.Format("2006-01-02T15:04:05")
					transaction.TransactionDate = &value
				}

				descriptions := make([]string, 0, 6)
				for _, word := range row.Words {
					switch {
					// The amount column is right-aligned to a fixed edge, so a
					// nine-figure amount starts left of where a short one does and
					// can cross into the description band. Membership follows the
					// right edge, and the test runs before the description band
					// because the two overlap at the left.
					case word.X1 > 600 && word.X1 <= 680 && inquiryAmount.MatchString(word.Text):
						if amount, err := parseSigned(word.Text); err == nil {
							transaction.Amount = amount
						}
					case word.X0 >= 300 && word.X0 < 598:
						descriptions = append(descriptions, word.Text)
					case word.X0 >= 675 && word.X0 < 740 && (word.Text == "C" || word.Text == "D"):
						transaction.IsCredit = word.Text == "C"
					case word.X0 >= 740 && inquiryAmount.MatchString(word.Text):
						if balance, err := parseSigned(word.Text); err == nil {
							transaction.RunningBalance = balance
						}
					}
				}
				transaction.Description = strings.Join(descriptions, " ")
				pending = transaction
				continue
			}

			if pending == nil {
				continue
			}

			// The time is printed on the first continuation row.
			if pending.TransactionDate != nil {
				for _, word := range row.Words {
					if word.X0 >= 50 && word.X0 < 120 && inquiryTime.MatchString(word.Text) {
						if moment, err := time.Parse("15.04.05", word.Text); err == nil {
							if parsed, err := time.Parse(
								"2006-01-02T15:04:05",
								*pending.TransactionDate,
							); err == nil {
								merged := time.Date(parsed.Year(), parsed.Month(), parsed.Day(),
									moment.Hour(), moment.Minute(), moment.Second(), 0, time.UTC)
								value := merged.Format("2006-01-02T15:04:05")
								pending.TransactionDate = &value
							}
						}
						break
					}
				}
			}

			continuation := make([]string, 0, 6)
			for _, word := range row.Words {
				if word.X0 >= 300 && word.X0 < 598 {
					continuation = append(continuation, word.Text)
				}
			}
			if len(continuation) > 0 {
				pending.Description += "\n" + strings.Join(continuation, " ")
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
	return info, transactions
}

func inquiryDateWord(row pdfdoc.Row) *pdfdoc.Word {
	for index, word := range row.Words {
		if word.X0 >= 50 && word.X0 < 120 && inquiryDate.MatchString(word.Text) {
			return &row.Words[index]
		}
	}
	return nil
}

// inquiryInfo reads the header that repeats on every page until all three
// fields are known.
func inquiryInfo(pages []pdfdoc.Page) BankInfo {
	info := BankInfo{}
	for _, page := range pages {
		for _, row := range page.Rows {
			text := strings.TrimSpace(row.Content)
			if match := inquiryAccnt.FindStringSubmatch(text); match != nil {
				account, name, currency := match[1], strings.TrimSpace(match[2]), match[3]
				info.AccountNumber = &account
				info.CustomerName = &name
				info.Currency = &currency
			}
			if match := inquiryPeriod.FindStringSubmatch(text); match != nil {
				value := match[1] + " - " + match[2]
				info.Periode = &value
			}
			if info.AccountNumber != nil && info.Periode != nil && info.Currency != nil {
				return info
			}
		}
	}
	return info
}

// ---------------------------------------------------------------------------

func parseSigned(text string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(text), ",", ""), 64)
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func isAccountNumber(text string) bool {
	if len(text) != 10 {
		return false
	}
	_, err := strconv.Atoi(text)
	return err == nil
}

func containsAny(text string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
