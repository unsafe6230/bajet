package permata

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// ErrNoLayout means the sidecar returned plain text where the parser needs
// words with coordinates.
var ErrNoLayout = errors.New("permata: statement needs the PDF layout")

// Parser implements scanpipe.Parser and scanpipe.Direct.
type Parser struct{}

var (
	// The statement period is the only place the year appears, and transactions
	// print only dd/mm, so the year is inferred once per document.
	periodeRegex = regexp.MustCompile(`(\d+\s+\w+\s+\d{4})\s*[-\x{2013}]\s*(\d+\s+\w+\s+\d{4})`)
	yearRegex    = regexp.MustCompile(`(\d{4})`)
	dateDDMM     = regexp.MustCompile(`^(\d{2})/(\d{2})$`)

	cifRegex     = regexp.MustCompile(`No\.CIF\s*(\S+)`)
	accountRegex = regexp.MustCompile(`No\.\s*Rekening\s*(\d+)`)
	cabangRegex  = regexp.MustCompile(`Cabang\s+(.+)`)
	currencyRe   = regexp.MustCompile(`Mata Uang\s+(\S+)`)
	numberRegex  = regexp.MustCompile(`(\d+)`)

	reportDateRegex    = regexp.MustCompile(`Tanggal Laporan\s+(.+?)(?:\s*$|\s+Statement)`)
	reportDateFallback = regexp.MustCompile(`Tanggal Laporan\s+(.+)`)
	totalRowRegex      = regexp.MustCompile(`^TOTAL\s`)

	tableMarkers = []string{"TGL", "VALUTA", "URAIAN", "DEBET", "KREDIT", "SALDO"}
	stopMarkers  = []string{
		"HALAMAN/PAGE", "PT BANK PERMATA", "PERMATABANK.COM",
		"LEMBAGA PENJAMIN", "DISCLAIMER", "REALISASI", "BUTUH TARIK",
	}
	pageHeaderMarkers = []string{
		"REKENING KORAN", "ACCOUNT STATEMENT", "UNIT USAHA",
		"PERIODE LAPORAN", "STATEMENT PERIOD", "TANGGAL LAPORAN",
		"STATEMENT DATE", "NO.CIF", "CIF NO.", "NO. REKENING",
		"ACCOUNT NO.", "CABANG", "BRANCH", "NAMA PRODUK",
		"PRODUCT NAME", "MATA UANG", "CURRENCY",
	}
	// nameBlacklist is the legacy stop-list, verbatim. It names one year, which
	// is why a statement from a different year can pick the period text as part
	// of the customer name.
	nameBlacklist = map[string]struct{}{
		"KEPADA": {}, "YTH": {}, "PERIODE": {}, "LAPORAN": {}, "STATEMENT": {},
		"PERIOD": {}, "TANGGAL": {}, "REKENING": {}, "KORAN": {}, "ACCOUNT": {},
		"UNIT": {}, "USAHA": {}, "SYARIAH": {}, "NO.CIF": {}, "CIF": {}, "NO.": {},
		"RINGKASAN": {}, "SIMPANAN": {}, "TOTAL": {}, "BR": {}, "KAB": {}, "KOTA": {},
		"KEC": {}, "KEL": {}, "DESA": {}, "GIANYAR": {}, "JANUARI": {}, "FEBRUARI": {},
		"MARET": {}, "APRIL": {}, "MEI": {}, "JUNI": {}, "JULI": {}, "AGUSTUS": {},
		"SEPTEMBER": {}, "OKTOBER": {}, "NOVEMBER": {}, "DESEMBER": {}, "2026": {},
	}
	addressBlacklist = map[string]struct{}{
		"KEPADA": {}, "YTH": {}, "TO": {}, ":": {},
		"Periode": {}, "Laporan": {}, "Statement": {}, "Period": {},
		"Tanggal": {}, "Date": {},
	}
	productBlacklist = map[string]struct{}{
		"Cabang": {}, "Branch": {}, "Nama": {}, "Produk": {},
		"Product": {}, "Name": {}, "Mata": {}, "Uang": {},
		"Currency": {}, "terkait": {}, "pemrosesan": {},
		"Data": {}, "Pribadi": {}, "di": {}, "Permata": {},
		"Bank,": {}, "mohon": {}, "mengakses": {},
	}
	indonesianMonths = map[string]int{
		"JANUARI": 1, "FEBRUARI": 2, "MARET": 3, "APRIL": 4, "MEI": 5, "JUNI": 6,
		"JULI": 7, "AGUSTUS": 8, "SEPTEMBER": 9, "OKTOBER": 10, "NOVEMBER": 11, "DESEMBER": 12,
	}
)

// columns are copied from the legacy parser. The page is wide, so the four
// amount columns sit far apart.
func columns() map[string]stmt.Column {
	t := 3.0
	return map[string]stmt.Column{
		"date_tgl":    {Start: 85, End: 175, Tolerance: t},
		"date_valuta": {Start: 260, End: 380, Tolerance: t},
		"description": {Start: 425, End: 1110, Tolerance: t},
		"debit":       {Start: 1110, End: 1310, Tolerance: t},
		"credit":      {Start: 1450, End: 1650, Tolerance: t},
		"balance":     {Start: 1800, End: 2030, Tolerance: t},
	}
}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	if isTransactionHistory(text.Layout.Pages) {
		return historyStatement(text, in), nil
	}

	info, transactions := parseDocument(text.Layout.Pages)

	statement := Statement{
		Info:             info,
		PDFMetadata:      metadata(text.Layout.Meta, in),
		TransactionCount: len(transactions),
		Transactions:     transactions,
	}
	if len(transactions) > 0 {
		first := transactions[0]
		opening := first.RunningBalance
		switch {
		case first.DebitAmount > 0:
			opening += first.DebitAmount
		case first.CreditAmount > 0:
			opening -= first.CreditAmount
		}
		statement.OpeningBalance = opening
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

// historyStatement builds the payload for the Transaction History layout. The
// printed summary is authoritative: if a transaction row was missed, the
// validator compares the printed totals with the parsed rows and says so.
func historyStatement(text scanpipe.Text, in scanpipe.Input) Statement {
	info, transactions, summary := parseHistory(text.Layout.Pages)

	statement := Statement{
		Info:             info,
		PDFMetadata:      metadata(text.Layout.Meta, in),
		TransactionCount: len(transactions),
		Transactions:     transactions,
	}
	statement.OpeningBalance = summary.opening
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
	if summary.hasOpening {
		statement.OpeningBalance = summary.opening
	}
	if summary.hasClosing {
		statement.ClosingBalance = summary.closing
	}
	if summary.hasTotalCredit {
		statement.TotalCreditAmount = summary.totalCredit
	}
	if summary.hasTotalDebit {
		statement.TotalDebitAmount = summary.totalDebit
	}
	return statement
}

// parseDocument reads the header block first, because the year of every
// transaction comes from the period printed in it.
func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	info := BankInfo{}
	year := inferYear(pages)
	extractHeaderInfo(pages, &info)

	cols := columns()
	found := make([]*Transaction, 0, 64)
	var current *Transaction

	for _, page := range pages {
		// Like the legacy parser, the "inside the table" flag is per page: the
		// header is reprinted at the top of every continuation page.
		afterHeader := false
		for _, row := range page.Rows {
			if afterHeader {
				isNew, next, stop := ingestRow(current, row.Words, cols, page.Page, year)
				current = next
				if isNew && current != nil {
					found = append(found, current)
				}
				if stop {
					break
				}
				continue
			}
			if detectTableHeader(row.Words) {
				afterHeader = true
			}
		}
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions
}

// extractHeaderInfo reads the account block. Page 1 carries the recipient and
// the period, page 2 carries the account, CIF, branch and product.
func extractHeaderInfo(pages []pdfdoc.Page, info *BankInfo) {
	if len(pages) == 0 {
		return
	}
	page1 := pageText(pages[0])
	page2 := ""
	if len(pages) > 1 {
		page2 = pageText(pages[1])
	}

	if match := periodeRegex.FindStringSubmatch(page1 + "\n" + page2); match != nil {
		value := match[1] + " - " + match[2]
		info.Periode = &value
	}

	// The recipient name shares its visual line with the period, so the row is
	// walked word by word and stopped at the right-hand block.
	limit := len(pages)
	if limit > 2 {
		limit = 2
	}
	for _, page := range pages[:limit] {
		for _, row := range page.Rows {
			parts := make([]string, 0, 4)
		words:
			for _, word := range row.Words {
				text := strings.TrimSpace(word.Text)
				if word.X0 >= 500 || word.Top < 450 || word.Top > 550 {
					break
				}
				if isAllUpper(text) && len(text) >= 1 && !inSet(nameBlacklist, text) && !strings.HasPrefix(text, "0") {
					parts = append(parts, text)
					continue
				}
				if len(parts) > 0 {
					break words
				}
			}
			if len(parts) > 0 {
				value := strings.Join(parts, " ")
				info.CustomerName = &value
				break
			}
		}
		if info.CustomerName != nil {
			break
		}
	}

	// The address is collected word by word and de-duplicated: the legacy parser
	// kept the first occurrence of each word, in reading order.
	address := make([]string, 0, 8)
	seen := make(map[string]struct{}, 8)
	for _, page := range pages[:limit] {
		for _, row := range page.Rows {
			for _, word := range row.Words {
				if word.Top < 530 || word.Top > 650 || word.X0 >= 400 {
					continue
				}
				text := strings.TrimSpace(word.Text)
				if text == "" || inSet(addressBlacklist, text) {
					continue
				}
				if _, exists := seen[text]; exists {
					continue
				}
				seen[text] = struct{}{}
				address = append(address, text)
			}
		}
	}
	if len(address) > 0 {
		value := strings.Join(address, " ")
		info.CustomerAddress = &value
	}

	if match := cifRegex.FindStringSubmatch(page2); match != nil {
		value := strings.TrimSpace(match[1])
		info.CIFNumber = &value
	} else {
		lines := strings.Split(page2, "\n")
		for index, line := range lines {
			if !strings.Contains(line, "No.CIF") || index+1 >= len(lines) {
				continue
			}
			next := strings.TrimSpace(lines[index+1])
			if next != "" && !strings.Contains(next, "CIF") && !strings.Contains(next, "No.") {
				fields := strings.Fields(next)
				if len(fields) > 0 {
					info.CIFNumber = &fields[0]
				}
				break
			}
		}
	}

	if match := accountRegex.FindStringSubmatch(page2); match != nil {
		value := strings.TrimSpace(match[1])
		info.AccountNumber = &value
	} else {
		lines := strings.Split(page2, "\n")
		for index, line := range lines {
			if !strings.Contains(line, "No. Rekening") && !strings.Contains(line, "Account No") {
				continue
			}
			if index+1 >= len(lines) {
				continue
			}
			if match := numberRegex.FindStringSubmatch(lines[index+1]); match != nil {
				value := match[1]
				info.AccountNumber = &value
				break
			}
		}
	}

	if match := cabangRegex.FindStringSubmatch(page2); match != nil {
		value := strings.TrimSpace(match[1])
		info.Cabang = &value
	}

	// The product name is printed to the right of its label on page 2 only; the
	// same label exists on page 1 as a summary-table header.
	if len(pages) > 1 {
		for _, row := range pages[1].Rows {
			found := false
			for _, word := range row.Words {
				if word.Top < 960 || word.Top > 985 || word.X0 < 350 || word.X0 > 600 {
					continue
				}
				text := strings.TrimSpace(word.Text)
				if text == "" || inSet(productBlacklist, text) {
					continue
				}
				parts := make([]string, 0, 4)
				for _, candidate := range row.Words {
					if candidate.X0 < 350 || candidate.X0 > 600 ||
						strings.TrimSpace(candidate.Text) == "" {
						continue
					}
					parts = append(parts, strings.TrimSpace(candidate.Text))
				}
				value := strings.Join(parts, " ")
				info.Product = &value
				found = true
				break
			}
			if found {
				break
			}
		}
	}

	if match := currencyRe.FindStringSubmatch(page2); match != nil {
		candidate := strings.TrimSpace(match[1])
		if candidate != "Jumlah" && candidate != "Rekening" && candidate != "Saldo" {
			value := candidate
			info.Currency = &value
		}
	}

	var dateText string
	if match := reportDateRegex.FindStringSubmatch(page2); match != nil {
		dateText = strings.TrimSpace(match[1])
	} else if match := reportDateFallback.FindStringSubmatch(page2); match != nil {
		dateText = strings.TrimSpace(match[1])
	}
	if dateText != "" {
		if parsed, ok := parseIndonesianDate(dateText); ok {
			info.ReportDate = &parsed
		}
	}
}

// inferYear takes the first four-digit number in the document that looks like a
// year. The legacy default was 2026, and it is kept.
func inferYear(pages []pdfdoc.Page) int {
	for _, page := range pages {
		for _, row := range page.Rows {
			match := yearRegex.FindStringSubmatch(row.Content)
			if match == nil {
				continue
			}
			year, err := strconv.Atoi(match[1])
			if err == nil && year >= 2000 && year <= 2100 {
				return year
			}
		}
	}
	return 2026
}

func parseIndonesianDate(text string) (string, bool) {
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) < 3 {
		return "", false
	}
	day, err := strconv.Atoi(fields[0])
	if err != nil {
		return "", false
	}
	month, exists := indonesianMonths[strings.ToUpper(fields[1])]
	if !exists {
		return "", false
	}
	year, err := strconv.Atoi(fields[2])
	if err != nil {
		return "", false
	}
	if year < 2000 || year > 2100 || day < 1 || day > 31 {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d-%02dT00:00:00", year, month, day), true
}

// detectTableHeader needs four of the six column labels.
func detectTableHeader(words []pdfdoc.Word) bool {
	if len(words) < 5 {
		return false
	}
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, strings.ToUpper(word.Text))
	}
	combined := strings.Join(parts, " ")
	matches := 0
	for _, marker := range tableMarkers {
		if strings.Contains(combined, marker) {
			matches++
		}
	}
	return matches >= 4
}

// isStopRow reports whether the row ends the table: the "Total" summary, a bare
// amount in the debit column, or the disclaimer footer.
func isStopRow(words []pdfdoc.Word) bool {
	if len(words) == 0 {
		return true
	}
	limit := len(words)
	if limit > 6 {
		limit = 6
	}
	parts := make([]string, 0, limit)
	for _, word := range words[:limit] {
		parts = append(parts, strings.ToUpper(word.Text))
	}
	upper := strings.TrimSpace(strings.Join(parts, " "))

	if upper == "TOTAL" || totalRowRegex.MatchString(upper) {
		return true
	}
	if words[0].X0 > 1000 {
		if _, err := parseAmount(words[0].Text); err == nil {
			return true
		}
	}
	for _, marker := range stopMarkers {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

// isHeaderArtifact reports whether a continuation page reprinted its header.
func isHeaderArtifact(words []pdfdoc.Word, page int) bool {
	if len(words) == 0 || page <= 1 {
		return false
	}
	if words[0].Top > 400 {
		return false
	}
	limit := len(words)
	if limit > 6 {
		limit = 6
	}
	parts := make([]string, 0, limit)
	for _, word := range words[:limit] {
		parts = append(parts, strings.ToUpper(word.Text))
	}
	upper := strings.Join(parts, " ")
	for _, marker := range pageHeaderMarkers {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

func ingestRow(
	prev *Transaction,
	words []pdfdoc.Word,
	cols map[string]stmt.Column,
	page int,
	year int,
) (bool, *Transaction, bool) {
	if len(words) == 0 {
		return false, prev, false
	}
	if isStopRow(words) {
		return false, prev, true
	}

	limit := len(words)
	if limit > 8 {
		limit = 8
	}
	parts := make([]string, 0, limit)
	for _, word := range words[:limit] {
		parts = append(parts, strings.ToUpper(word.Text))
	}
	upper := strings.Join(parts, " ")

	if strings.Contains(upper, "(DD/MM)") || strings.Contains(upper, "TRX. DATE") {
		return false, prev, false
	}
	if isHeaderArtifact(words, page) {
		return false, prev, false
	}
	if strings.Contains(upper, "SALDO AWAL") {
		return false, prev, false
	}

	first := words[0]
	hasDate := false
	var date *string
	if dateDDMM.MatchString(first.Text) && cols["date_tgl"].InPosition(first.X0) {
		if parsed, ok := dayMonth(first.Text, year); ok {
			date = &parsed
			hasDate = true
		}
	}
	if !hasDate {
		if prev != nil {
			readSupplementary(prev, words, cols)
		}
		return false, prev, false
	}

	transaction := &Transaction{TransactionDate: date}
	remaining := words[1:]

	if len(remaining) > 0 && dateDDMM.MatchString(remaining[0].Text) &&
		cols["date_valuta"].InPosition(remaining[0].X0) {
		if parsed, ok := dayMonth(remaining[0].Text, year); ok {
			transaction.ValutaDate = &parsed
			remaining = remaining[1:]
		}
	}

	if len(remaining) > 0 {
		last := remaining[len(remaining)-1]
		if balance, err := parseAmount(
			last.Text,
		); err == nil &&
			cols["balance"].InPosition(last.X0) {
			transaction.RunningBalance = balance
			remaining = remaining[:len(remaining)-1]
		}
	}

	readSupplementary(transaction, remaining, cols)
	return true, transaction, false
}

func readSupplementary(transaction *Transaction, words []pdfdoc.Word, cols map[string]stmt.Column) {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		text := strings.TrimSpace(word.Text)
		if text == "" {
			continue
		}
		if cols["debit"].InPosition(word.X0) {
			amount, err := parseAmount(text)
			if err != nil {
				parts = append(parts, text)
			} else if amount > 0 {
				transaction.DebitAmount = amount
			}
			continue
		}
		if cols["credit"].InPosition(word.X0) {
			amount, err := parseAmount(text)
			if err != nil {
				parts = append(parts, text)
			} else if amount > 0 {
				transaction.CreditAmount = amount
			}
			continue
		}
		if cols["balance"].InPosition(word.X0) {
			// A balance is never a description; only unparseable text falls
			// through, which is what the legacy parser did.
			if _, err := parseAmount(text); err != nil {
				parts = append(parts, text)
			}
			continue
		}
		parts = append(parts, text)
	}

	if len(parts) > 0 {
		separator := ""
		if transaction.Description != "" {
			separator = " "
		}
		transaction.Description += separator + strings.Join(parts, " ")
	}
}

// parseAmount converts Permata's Indonesian format: dot thousands, comma
// decimal, and parentheses for a negative amount.
func parseAmount(text string) (float64, error) {
	if text == "" {
		return 0, errors.New("permata: empty amount")
	}
	cleaned := strings.TrimSpace(text)
	if strings.HasPrefix(cleaned, "(") && strings.HasSuffix(cleaned, ")") {
		cleaned = "-" + cleaned[1:len(cleaned)-1]
	}
	cleaned = strings.ReplaceAll(cleaned, ".", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")
	cleaned = strings.ReplaceAll(cleaned, "\u2212", "-")
	cleaned = strings.ReplaceAll(cleaned, "\u2013", "-")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("permata: cannot parse amount %q", text)
	}
	return value, nil
}

func dayMonth(text string, year int) (string, bool) {
	match := dateDDMM.FindStringSubmatch(text)
	if match == nil {
		return "", false
	}
	day, err := strconv.Atoi(match[1])
	if err != nil {
		return "", false
	}
	month, err := strconv.Atoi(match[2])
	if err != nil {
		return "", false
	}
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d-%02dT00:00:00", year, month, day), true
}

func pageText(page pdfdoc.Page) string {
	lines := make([]string, 0, len(page.Rows))
	for _, row := range page.Rows {
		if len(row.Words) == 0 {
			continue
		}
		lines = append(lines, row.Content)
	}
	return strings.Join(lines, "\n")
}

// isAllUpper mirrors str.isupper(): at least one cased character, none of them
// lowercase. Digits and punctuation are ignored.
func isAllUpper(text string) bool {
	cased := false
	for _, character := range text {
		switch {
		case character >= 'a' && character <= 'z':
			return false
		case character >= 'A' && character <= 'Z':
			cased = true
		}
	}
	return cased
}

func inSet(set map[string]struct{}, value string) bool {
	_, exists := set[value]
	return exists
}

func metadata(meta *pdfdoc.Meta, in scanpipe.Input) *PDFMetadata {
	out := &PDFMetadata{
		Security: &Security{
			AllowsPrinting:     true,
			AllowsCopying:      true,
			AllowsModification: true,
		},
		Fonts: []Font{},
	}
	size := in.Size
	out.FileSizeBytes = &size
	hash := in.ID
	out.FileHashSHA1 = &hash

	if meta == nil {
		return out
	}
	if meta.PDFVersion != "" {
		version := meta.PDFVersion
		out.PDFVersion = &version
	}
	pageCount := meta.PageCount
	out.PageCount = &pageCount
	out.Title = meta.Title
	out.Author = meta.Author
	out.Producer = meta.Producer
	out.Creator = meta.Creator
	out.CreationDate = meta.CreationDate
	out.ModificationDate = meta.ModificationDate
	out.Security.IsEncrypted = meta.Encrypted
	out.Security.HasPassword = meta.Encrypted
	for _, font := range meta.Fonts {
		out.Fonts = append(out.Fonts, Font{
			Name:       font.Name,
			Type:       font.Type,
			Encoding:   font.Encoding,
			IsEmbedded: font.IsEmbedded,
		})
	}
	return out
}
