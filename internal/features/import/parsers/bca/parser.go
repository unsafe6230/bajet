package bca

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
)

// column is an x range on the page. Statement columns are printed at fixed
// positions, so position is what separates the amount from the balance.
type column struct {
	start     float64
	end       float64
	tolerance float64
}

func (c column) inPosition(value float64) bool {
	return value >= c.start-c.tolerance && value <= c.end+c.tolerance
}

// band is a y range, used only for the customer header block.
type band struct {
	start     float64
	end       float64
	tolerance float64
}

func (b band) inPosition(value float64) bool {
	return value >= b.start-b.tolerance && value <= b.end+b.tolerance
}

// defaultColumns is copied from the legacy parser: they were hand-measured
// against real BCA exports and two exports differ in where the date column
// starts, hence the wide date range.
func defaultColumns() map[string]column {
	t := 2.0
	return map[string]column{
		"date":          {25, 50, t},
		"description1":  {80, 170, t},
		"description2":  {190, 270, t},
		"branch_code":   {280, 330, t},
		"amount":        {370, 460, t},
		"balance":       {500, 570, t},
		"summary_first": {90, 130, t},
	}
}

var (
	productRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*rekening\s*([\w\s]+).*`),
		regexp.MustCompile(`(?i)^.*product\s*:\s*([\w\s]+).*`),
	}
	branchRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*(KCU|KC|KCP|KK|UUS)\s+([\w\d\s]+)\s*`),
		regexp.MustCompile(`(?i)^.*cabang\s*:\s*([\w\s]+).*`),
	}
	accountNumberRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*rekening\s*:\s*(\d{10}).*`),
		regexp.MustCompile(`(?i)^.*no\s*\.\s*rek\s*:\s*(\d{10}).*`),
		regexp.MustCompile(`(?i)^.*account\s*number\s*:\s*(\d{10}).*`),
	}
	periodeRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*periode\s*:\s*(\d{2}/\d{2}/\d{4}\s*-\s*\d{2}/\d{2}/\d{4})\s*`),
		regexp.MustCompile(
			`(?i)^.*periode\s*:\s*(JANUARI|FEBRUARI|MARET|APRIL|MEI|JUNI|JULI|AGUSTUS|SEPTEMBER|OKTOBER|NOVEMBER|DESEMBER)\s+(\d{4})\s*`,
		),
		regexp.MustCompile(
			`(?i)^.*period\s*:\s*(JANUARI|FEBRUARI|MARET|APRIL|MEI|JUNI|JULI|AGUSTUS|SEPTEMBER|OKTOBER|NOVEMBER|DESEMBER)\s+(\d{4})\s*`,
		),
	}
	currencyRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^.*mata\s*uang\s*:\s*([\w\s]+).*`),
		regexp.MustCompile(`(?i)^.*currency\s*:\s*([\w\s]+).*`),
	}
	yearRegex        = regexp.MustCompile(`^\d{4}$`)
	dateInTextRegex  = regexp.MustCompile(`\d{2}/\d{2}/(\d{4})`)
	tableHeaderWords = []string{"TANGGAL", "KETERANGAN", "CBG", "MUTASI", "SALDO"}
)

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("bca: source returned no layout")

// Parser implements scanpipe.Parser and scanpipe.Direct. System and Prompt
// exist only to satisfy the interface; this slice never asks the model.
type Parser struct{}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, transactions := parseDocument(text.Layout.Pages)

	statement := Statement{
		Info:             info,
		PDFMetadata:      metadata(text.Layout.Meta, in),
		Transactions:     transactions,
		TransactionCount: len(transactions),
	}
	if len(transactions) > 0 {
		statement.OpeningBalance = transactions[0].RunningBalance
		statement.ClosingBalance = transactions[len(transactions)-1].RunningBalance
	}
	credits := make([]float64, 0, len(transactions))
	debits := make([]float64, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.IsCredit {
			statement.TotalCredit++
			credits = append(credits, transaction.Amount)
			continue
		}
		statement.TotalDebit++
		debits = append(debits, transaction.Amount)
	}
	statement.TotalCreditAmount = sumCompensated(credits)
	statement.TotalDebitAmount = sumCompensated(debits)
	return statement, nil
}

// sumCompensated adds in Neumaier order. Plain accumulation drifts: on a
// 1.400-transaction statement the cents stop matching the reference, and a
// statement total that is off by Rp0.002 is still a different number.
func sumCompensated(values []float64) float64 {
	sum := 0.0
	compensation := 0.0
	for _, value := range values {
		total := sum + value
		if math.Abs(sum) >= math.Abs(value) {
			compensation += (sum - total) + value
		} else {
			compensation += (value - total) + sum
		}
		sum = total
	}
	return sum + compensation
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
	out.PDFVersion = optional(meta.PDFVersion)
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

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// parseDocument walks the pages in reading order.
//
// The legacy parser reset its "inside the transaction table" flag at the start
// of every page and re-detected the table header there, which is why a
// multi-page statement still yields every transaction. The header *fields*
// (account number, period, customer block) are read from page 1 only.
func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	columns := defaultColumns()
	info := BankInfo{}
	// Pointers, not values: the legacy parser appends the transaction object and
	// then keeps mutating it from the continuation rows that follow, so a copy
	// here would lose every description line after the first.
	found := make([]*Transaction, 0, 64)
	var current *Transaction
	year := "1900"
	headerDetected := false

	customerColumn := column{start: 25, end: 160, tolerance: 2}
	customerBand := band{start: 95, end: 165, tolerance: 2}

	for _, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			if afterHeader {
				isNew, next, stop := ingest(current, row.Words, columns, year)
				if isNew && next != nil {
					found = append(found, next)
				}
				current = next
				if stop {
					break
				}
				continue
			}

			// Header fields are read once, but the table header is looked for on
			// every page: a 30-page statement repeats it, and without this the
			// rows after page 1 would never be ingested.
			if page.Page == 1 && !headerDetected {
				if year == "1900" {
					year = yearFromRow(row.Words)
				}
				parseHeader(row.Content, &info)
				branchPrefix := ""
				for i := range row.Words {
					parseCustomerAndBranch(
						&row.Words[i],
						&info,
						customerColumn,
						customerBand,
						&branchPrefix,
					)
				}
			}
			if detectTableHeader(row.Words) >= 4 {
				afterHeader = true
				headerDetected = true
				current = nil
			}
		}
	}
	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions
}

func yearFromRow(words []pdfdoc.Word) string {
	for _, word := range words {
		text := strings.TrimSpace(word.Text)
		if yearRegex.MatchString(text) {
			if value, err := strconv.Atoi(text); err == nil && value >= 2000 && value <= 2100 {
				return strconv.Itoa(value)
			}
		}
		if match := dateInTextRegex.FindStringSubmatch(text); match != nil {
			return match[1]
		}
	}
	return "1900"
}

func parseHeader(content string, info *BankInfo) {
	if info.Product == nil {
		info.Product = matchGroup(content, productRegexes, 1)
	}
	if info.AccountNumber == nil {
		info.AccountNumber = matchGroup(content, accountNumberRegexes, 1)
	}
	if info.Currency == nil {
		info.Currency = matchGroup(content, currencyRegexes, 1)
	}
	if info.Periode == nil {
		for _, pattern := range periodeRegexes {
			match := pattern.FindStringSubmatch(content)
			if match == nil {
				continue
			}
			periode := strings.TrimSpace(match[1])
			if len(match) > 2 && strings.TrimSpace(match[2]) != "" {
				periode += " " + strings.TrimSpace(match[2])
			}
			info.Periode = &periode
			return
		}
	}
}

func matchGroup(content string, patterns []*regexp.Regexp, group int) *string {
	for _, pattern := range patterns {
		match := pattern.FindStringSubmatch(content)
		if match == nil || len(match) <= group {
			continue
		}
		value := strings.TrimSpace(match[group])
		return &value
	}
	return nil
}

func parseCustomerAndBranch(
	word *pdfdoc.Word,
	info *BankInfo,
	detailColumn column,
	detailBand band,
	prefix *string,
) {
	text := strings.TrimSpace(word.Text)
	upper := strings.ToUpper(text)

	if info.Branch == nil && word.Top >= 45 && word.Top <= 75 {
		for _, pattern := range branchRegexes {
			if pattern.MatchString(text) {
				branch := text
				info.Branch = &branch
				return
			}
		}
		switch upper {
		case "KCU", "KC", "KCP", "KK", "UUS":
			*prefix = upper
			return
		}
		if *prefix != "" && word.X0 >= 30 && word.X0 <= 80 && word.Top >= 45 && word.Top <= 75 {
			branch := *prefix + " " + text
			info.Branch = &branch
			*prefix = ""
		}
		return
	}

	// Newer exports print the customer name above the address block; those
	// rows carry their own y band.
	if word.Top >= 70 && word.Top < 90 && word.X0 >= 20 && word.X0 <= 250 {
		info.CustomerName = appendWord(info.CustomerName, text)
		return
	}
	if info.CustomerName != nil && word.Top >= 90 && word.Top <= 165 && word.X0 >= 20 &&
		word.X0 <= 250 {
		info.CustomerAddress = appendWord(info.CustomerAddress, text)
		return
	}

	if !detailColumn.inPosition(word.X0) || !detailBand.inPosition(word.Top) {
		return
	}
	switch upper {
	case "HALAMAN", "PERIODE", "MATA", "UANG", "CATATAN:", "DSN", "RT", "RW", "KAB":
		return
	}
	if isDigits(text) && len(text) <= 3 {
		return
	}

	if info.CustomerName == nil {
		name := text
		info.CustomerName = &name
		return
	}
	if info.CustomerAddress == nil {
		if addressStartsHere(upper) {
			address := text
			info.CustomerAddress = &address
			return
		}
		info.CustomerName = appendWord(info.CustomerName, text)
		return
	}
	info.CustomerAddress = appendWord(info.CustomerAddress, text)
}

func addressStartsHere(upper string) bool {
	for _, indicator := range []string{"KARANGDUREN", "TENGARAN", "JL", "JALAN", "DSN", "RT", "RW", "KAB"} {
		if strings.Contains(upper, indicator) {
			return true
		}
	}
	return false
}

func appendWord(target *string, text string) *string {
	if target == nil {
		value := text
		return &value
	}
	value := *target + " " + text
	return &value
}

func isDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func detectTableHeader(words []pdfdoc.Word) int {
	if len(words) < 5 {
		return 0
	}
	score := 0.0
	for i := 0; i < 5; i++ {
		if words[i].Text == tableHeaderWords[i] {
			score++
			continue
		}
		if strings.Contains(strings.ToUpper(words[i].Text), tableHeaderWords[i]) {
			score += 0.5
		}
	}
	return int(score)
}

func isSummaryFooter(words []pdfdoc.Word) bool {
	if len(words) < 2 {
		return false
	}
	if words[0].Text != "SALDO" {
		return false
	}
	switch words[1].Text {
	case "AWAL", "AKHIR", ":":
		return true
	}
	return false
}

// ingest decides whether a row starts a new transaction, continues the current
// one, or ends the table.
func ingest(
	prev *Transaction,
	words []pdfdoc.Word,
	columns map[string]column,
	year string,
) (bool, *Transaction, bool) {
	if len(words) < 2 {
		if prev != nil {
			readSupplementary(prev, words, columns)
		}
		return false, prev, false
	}

	first := words[0]
	hasDate := false
	var date any

	if strings.ToUpper(strings.TrimSpace(first.Text)) == "PEND" {
		if columns["date"].inPosition(first.X0) {
			date = "PEND"
			hasDate = true
		}
	} else if parsed, ok := parseStatementDate(first.Text, year); ok {
		date = parsed
		hasDate = columns["date"].inPosition(first.X0)
	}

	if !hasDate {
		if isSummaryFooter(words) {
			return false, prev, true
		}
		if prev != nil {
			readSupplementary(prev, words, columns)
		}
		return false, prev, false
	}

	transaction := &Transaction{TransactionDate: date, DescriptionLine1: "", DescriptionLine2: ""}
	rest := words[1:]

	if len(rest) > 0 {
		last := rest[len(rest)-1]
		if balance, err := parseAmount(
			last.Text,
		); err == nil &&
			columns["balance"].inPosition(last.X0) {
			transaction.RunningBalance = balance
			rest = rest[:len(rest)-1]
		}
	}

	stop := readSupplementary(transaction, rest, columns)
	return true, transaction, stop
}

// parseStatementDate mirrors the legacy attempt: it concatenates the printed
// day/month with the statement year and parses as %d/%m/%Y. The legacy fallback
// formats (%d-%m-%Y, %d.%m.%Y, %d/%m/%y) can never match that string because
// of the separators, so they are not reproduced.
func parseStatementDate(text, year string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	parsed, err := time.Parse("02/01/2006", trimmed+"/"+year)
	if err != nil {
		return "", false
	}
	return parsed.Format("2006-01-02T15:04:05"), true
}

func readSupplementary(
	transaction *Transaction,
	words []pdfdoc.Word,
	columns map[string]column,
) bool {
	for i, word := range words {
		if i == 0 && strings.Contains(word.Text, "SALDO AWAL") &&
			columns["summary_first"].inPosition(word.X0) {
			return true
		}

		if columns["amount"].inPosition(word.X0) {
			if amount, err := parseAmount(word.Text); err == nil {
				isCredit := i == len(words)-1 || !strings.Contains(words[i+1].Text, "DB")
				transaction.IsCredit = isCredit
				transaction.Amount = amount
			}
		}

		if columns["description1"].inPosition(word.X0) {
			transaction.DescriptionLine1 = appendLine(transaction.DescriptionLine1, word.Text)
		}
		if columns["description2"].inPosition(word.X0) {
			transaction.DescriptionLine2 = appendLine(transaction.DescriptionLine2, word.Text)
		}
	}
	return false
}

func appendLine(target, text string) string {
	if target == "" {
		return text
	}
	return target + "\n" + text
}

// parseAmount accepts the forms BCA prints: 1,234,567 and (1,234,567).
func parseAmount(text string) (float64, error) {
	cleaned := strings.TrimSpace(strings.ReplaceAll(text, ",", ""))
	if strings.HasPrefix(cleaned, "(") && strings.HasSuffix(cleaned, ")") {
		value, err := strconv.ParseFloat(cleaned[1:len(cleaned)-1], 64)
		return -value, err
	}
	if strings.HasPrefix(cleaned, "-") {
		value, err := strconv.ParseFloat(cleaned[1:], 64)
		return -value, err
	}
	return strconv.ParseFloat(cleaned, 64)
}
