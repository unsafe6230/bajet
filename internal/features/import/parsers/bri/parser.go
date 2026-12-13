package bri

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
var ErrNoLayout = errors.New("bri: statement needs the PDF layout")

// Parser implements scanpipe.Parser and scanpipe.Direct.
type Parser struct{}

var (
	accountNumberRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*Rekening\s*:\s*(\d+)\s*`),
		regexp.MustCompile(`(?i)^.*Account\s*No\s*:\s*(\d+)\s*`),
	}
	productRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*Nama\s*Produk\s*:\s*([\w\s]+)\s*`),
		regexp.MustCompile(`(?i)^.*Product\s*Name\s*:\s*([\w\s]+)\s*`),
	}
	currencyRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*Valuta\s*:\s*(\w+)\s*`),
		regexp.MustCompile(`(?i)^.*Currency\s*:\s*(\w+)\s*`),
	}
	branchRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*Unit\s*Kerja\s*:\s*([\w\s]+)\s*`),
		regexp.MustCompile(`(?i)^.*Business\s*Unit\s*:\s*([\w\s]+)\s*`),
	}
	periodeRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(\d{2}/\d{2}/\d{2})\s*-\s*(\d{2}/\d{2}/\d{2})`),
		regexp.MustCompile(`(\d{2}/\d{2}/\d{4})\s*-\s*(\d{2}/\d{2}/\d{4})`),
	}
	reportDateRegex = regexp.MustCompile(`(?i)Tanggal\s+Laporan\s*:\s*(\d{2}/\d{2}/\d{2})`)
	summaryRegex    = regexp.MustCompile(
		`SALDO\s+AWAL|OPENING\s+BALANCE|TOTAL\s+TRANSAKSI|TOTAL\s+DEBIT|TERBILANG|IN\s+WORDS`,
	)

	dateRegex     = regexp.MustCompile(`^\d{2}/\d{2}/\d{2}$`)
	timeRegex     = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)
	dateTimeRegex = regexp.MustCompile(`^\d{2}/\d{2}/\d{2}\s+\d{2}:\d{2}:\d{2}$`)
)

// columns are copied from the legacy parser. BRI needs the wider ±3 tolerance:
// the export does not place the date column at one fixed x across templates.
func columns() map[string]stmt.Column {
	return map[string]stmt.Column{
		"date":        {Start: 35, End: 105, Tolerance: 3},
		"description": {Start: 105, End: 295, Tolerance: 3},
		"teller_id":   {Start: 295, End: 340, Tolerance: 3},
		"debit":       {Start: 375, End: 450, Tolerance: 3},
		"credit":      {Start: 475, End: 545, Tolerance: 3},
		"balance":     {Start: 575, End: 660, Tolerance: 3},
	}
}

// tableHeaderLabels is the word list the legacy detector matched against, one
// entry per statement column.
var tableHeaderLabels = []string{
	"Tanggal", "Transaction", "Date",
	"Uraian", "Description",
	"Teller", "User",
	"Debet", "Debit",
	"Kredit", "Credit",
	"Saldo", "Balance",
}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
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

// parseDocument walks the pages in reading order. The "inside the table" flag is
// reset at every page and re-detected from the repeated header, while the
// header *fields* are read from page 1 only — both behaviours are the legacy
// ones, and dropping either changes the transaction count.
func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	cols := columns()
	info := BankInfo{}
	// Pointers, not values: a transaction is created on its date row and then
	// keeps receiving the continuation rows that follow, so a copy would lose
	// every description after the first line.
	found := make([]*Transaction, 0, 64)
	var current *Transaction
	headerDetected := false

	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if afterHeader {
				isNew, next, stop := ingestRow(current, row.Words, cols)
				current = next
				if isNew && current != nil {
					found = append(found, current)
				}
				if stop {
					break
				}
				continue
			}
			if page.Page == 1 && !headerDetected {
				parseHeaderInfo(row, &info)
			}
			if detectTableHeader(row.Words) >= 5 {
				afterHeader = true
				headerDetected = true
			}
		}
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions
}

// parseHeaderInfo reads the account block. Every field is guarded, so the same
// label printed twice keeps the first value.
func parseHeaderInfo(row pdfdoc.Row, info *BankInfo) {
	content := row.Content

	if info.AccountNumber == nil {
		if value, ok := firstMatch(content, accountNumberRegexes); ok {
			info.AccountNumber = &value
		}
	}
	if info.Product == nil {
		if value, ok := firstMatch(content, productRegexes); ok {
			// The product name shares the row with the branch address.
			for _, keyword := range []string{"Alamat", "Unit Kerja", "Business Unit"} {
				if strings.Contains(value, keyword) {
					value = strings.TrimSpace(strings.Split(value, keyword)[0])
					break
				}
			}
			info.Product = &value
		}
	}
	if info.Currency == nil {
		if value, ok := firstMatch(content, currencyRegexes); ok {
			info.Currency = &value
		}
	}
	if info.Branch == nil {
		if value, ok := firstMatch(content, branchRegexes); ok {
			info.Branch = &value
		}
	}
	if info.Periode == nil {
		for _, pattern := range periodeRegexes {
			if match := pattern.FindStringSubmatch(content); match != nil {
				value := match[1] + " - " + match[2]
				info.Periode = &value
				break
			}
		}
	}
	if info.ReportDate == nil {
		if match := reportDateRegex.FindStringSubmatch(content); match != nil {
			if parsed, err := time.Parse("02/01/06", match[1]); err == nil {
				value := parsed.Format("2006-01-02T15:04:05")
				info.ReportDate = &value
			}
		}
	}

	// The recipient and its address sit in the left block, split by y: the name
	// is printed above the address. The period shares the name's row, which is
	// why the whole row cannot be used here.
	left := make([]pdfdoc.Word, 0, 8)
	for _, word := range row.Words {
		if word.X0 >= 35 && word.X0 < 250 && word.Top >= 120 && word.Top <= 200 {
			left = append(left, word)
		}
	}
	if len(left) > 0 {
		line := joinWords(left)
		firstTop := left[0].Top
		for _, word := range left[1:] {
			if word.Top < firstTop {
				firstTop = word.Top
			}
		}
		if info.CustomerName == nil && firstTop < 150 {
			info.CustomerName = &line
		} else if info.CustomerName != nil && firstTop >= 150 {
			if info.CustomerAddress != nil {
				joined := *info.CustomerAddress + " " + line
				info.CustomerAddress = &joined
			} else {
				info.CustomerAddress = &line
			}
		}
	}

	// The working-unit address is printed on the right, in two rows.
	if strings.Contains(content, "Alamat Unit Kerja") && info.BankAddress == nil {
		if value, ok := rightBlock(row.Words, 425); ok {
			info.BankAddress = &value
		}
	} else if info.BankAddress != nil && strings.Contains(content, "Business Unit Address") {
		if value, ok := rightBlock(row.Words, 425); ok {
			joined := *info.BankAddress + " " + value
			info.BankAddress = &joined
		}
	}
}

// detectTableHeader counts how many of the statement columns the row labels.
// Five of six is the legacy threshold.
func detectTableHeader(words []pdfdoc.Word) int {
	if len(words) < 5 {
		return 0
	}
	limit := len(words)
	if limit > 10 {
		limit = 10
	}

	found := make(map[string]bool, len(tableHeaderLabels))
	for _, word := range words[:limit] {
		text := strings.ToLower(word.Text)
		for _, label := range tableHeaderLabels {
			if strings.Contains(text, strings.ToLower(label)) {
				found[label] = true
			}
		}
	}

	count := 0
	for _, group := range [][]string{
		{"Tanggal", "Transaction", "Date"},
		{"Uraian", "Description"},
		{"Teller", "User"},
		{"Debet", "Debit"},
		{"Kredit", "Credit"},
		{"Saldo", "Balance"},
	} {
		for _, label := range group {
			if found[label] {
				count++
				break
			}
		}
	}
	return count
}

// ingestRow returns the transaction to keep (unchanged unless this row opens a
// new one) and whether the summary footer has been reached.
func ingestRow(
	prev *Transaction,
	words []pdfdoc.Word,
	cols map[string]stmt.Column,
) (bool, *Transaction, bool) {
	// Every page repeats the table header; it is not a transaction row.
	if detectTableHeader(words) >= 5 {
		return false, prev, false
	}
	if isSummaryRow(words) {
		return false, prev, true
	}
	if len(words) < 1 {
		return false, prev, false
	}

	// The current template separates date and time into two words; older files
	// carry them as one.
	first := words[0]
	var date *string
	hasDate := false
	consumed := 1

	switch {
	case dateTimeRegex.MatchString(first.Text):
		if parsed, err := time.Parse("02/01/06 15:04:05", first.Text); err == nil {
			date = formatDate(parsed)
			hasDate = cols["date"].InPosition(first.X0)
		}
	case dateRegex.MatchString(first.Text):
		parsed, err := time.Parse("02/01/06", first.Text)
		if err == nil {
			date = formatDate(parsed)
			hasDate = cols["date"].InPosition(first.X0)
			if len(words) > 1 && timeRegex.MatchString(words[1].Text) {
				if combined, err := time.Parse(
					"02/01/06 15:04:05",
					first.Text+" "+words[1].Text,
				); err == nil {
					date = formatDate(combined)
					consumed = 2
				}
			}
		}
	}

	if !hasDate {
		if prev != nil {
			readSupplementary(prev, words, cols)
		}
		return false, prev, false
	}

	transaction := &Transaction{TransactionDate: date}
	rest := words[consumed:]

	if len(rest) > 0 {
		last := rest[len(rest)-1]
		if balance, err := parseAmount(
			last.Text,
		); err == nil &&
			cols["balance"].InPosition(last.X0) {
			transaction.RunningBalance = balance
			rest = rest[:len(rest)-1]
		}
	}

	stop := readSupplementary(transaction, rest, cols)
	return true, transaction, stop
}

func isSummaryRow(words []pdfdoc.Word) bool {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, word.Text)
	}
	content := strings.ToUpper(strings.Join(parts, " "))
	return summaryRegex.MatchString(content)
}

// readSupplementary pulls the teller id, the amounts and the description text
// out of a row. It reports whether the row ended the statement.
func readSupplementary(
	transaction *Transaction,
	words []pdfdoc.Word,
	cols map[string]stmt.Column,
) bool {
	if isSummaryRow(words) {
		return true
	}

	description := make([]string, 0, 8)
	for _, word := range words {
		// The description range ends strictly before the teller column; the two
		// are only a few points apart, so this is a comparison, not a band.
		if word.X0 >= cols["teller_id"].Start && word.X0 < cols["teller_id"].End {
			if transaction.TellerID == "" {
				transaction.TellerID = strings.TrimSpace(word.Text)
			}
		}
		if cols["debit"].InPosition(word.X0) {
			if amount, err := parseAmount(word.Text); err == nil && amount > 0 {
				transaction.DebitAmount = amount
			}
		}
		if cols["credit"].InPosition(word.X0) {
			if amount, err := parseAmount(word.Text); err == nil && amount > 0 {
				transaction.CreditAmount = amount
			}
		}
		if word.X0 >= cols["description"].Start && word.X0 < cols["teller_id"].Start {
			description = append(description, strings.TrimSpace(word.Text))
		}
	}

	if len(description) > 0 {
		joined := strings.Join(description, " ")
		if transaction.Description != "" {
			transaction.Description += " " + joined
		} else {
			transaction.Description = joined
		}
	}
	return false
}

// parseAmount accepts BRI's comma-thousands, dot-decimal format. "0.00" is the
// template's placeholder for an empty column.
func parseAmount(text string) (float64, error) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(text, ",", ""))
	if cleaned == "" || cleaned == "0.00" {
		return 0, nil
	}
	return strconv.ParseFloat(cleaned, 64)
}

func formatDate(value time.Time) *string {
	formatted := value.Format("2006-01-02T15:04:05")
	return &formatted
}

func firstMatch(content string, patterns []*regexp.Regexp) (string, bool) {
	for _, pattern := range patterns {
		match := pattern.FindStringSubmatchIndex(content)
		if match == nil {
			continue
		}
		if len(match) < 4 || match[2] < 0 {
			return "", false
		}
		return strings.TrimSpace(content[match[2]:match[3]]), true
	}
	return "", false
}

func joinWords(words []pdfdoc.Word) string {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, strings.TrimSpace(word.Text))
	}
	return strings.Join(parts, " ")
}

func rightBlock(words []pdfdoc.Word, minX float64) (string, bool) {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		if word.X0 >= minX {
			parts = append(parts, word.Text)
		}
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, " "), true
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
