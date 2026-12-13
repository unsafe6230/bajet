package bpddiy

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// ErrNoLayout means the sidecar returned plain text where the parser needs
// words with coordinates.
var ErrNoLayout = errors.New("bpddiy: statement needs the PDF layout")

// Parser implements scanpipe.Parser and scanpipe.Direct.
type Parser struct{}

var (
	dateRegex     = regexp.MustCompile(`^(\d{2})-([A-Za-z]+)-(\d{4})$`)
	accountRegex  = regexp.MustCompile(`(?i)^.*No\.\s*Rekening\s*:\s*([\d]+).*`)
	tableKeywords = []string{
		"TGL",
		"TRANSAKSI",
		"KETERANGAN",
		"DEBET",
		"KREDIT",
		"JUMLAH",
		"SALDO",
	}
	descriptionWords = map[string]bool{
		"tgl": true, "transaksi": true, "keterangan": true,
		"debet": true, "kredit": true, "saldo": true,
	}

	// The month table is keyed by the printed capitalisation, exactly as the
	// legacy map was: "01-Jan-2026" parses, "01-JAN-2026" does not.
	indonesianMonths = map[string]time.Month{
		"Jan": 1, "Feb": 2, "Mar": 3, "Apr": 4, "Mei": 5, "Jun": 6,
		"Jul": 7, "Agu": 8, "Ags": 8, "Sep": 9, "Okt": 10, "Nov": 11, "Des": 12,
		"January": 1, "February": 2, "March": 3, "April": 4, "May": 5, "June": 6,
		"July": 7, "August": 8, "October": 10, "December": 12,
		"Januari": 1, "Februari": 2, "Maret": 3, "Juni": 6,
		"Juli": 7, "Agustus": 8, "Oktober": 10, "Desember": 12,
	}
)

type column struct {
	start     float64
	end       float64
	tolerance float64
}

func (c column) inPosition(value float64) bool {
	return value >= c.start-c.tolerance && value <= c.end+c.tolerance
}

// adjust widens the column to include a header label. The legacy parser moved
// the boundary outward by one tolerance, never inward, so a header printed left
// of the measure opens the column up.
func (c *column) adjust(value float64) {
	if value < c.start {
		c.start = value - c.tolerance
	} else if value > c.end {
		c.end = value + c.tolerance
	}
}

func defaultColumns() map[string]*column {
	t := 3.0
	return map[string]*column{
		"date":         {start: 40, end: 110, tolerance: t},
		"description":  {start: 115, end: 245, tolerance: t},
		"debit":        {start: 270, end: 355, tolerance: t},
		"credit":       {start: 370, end: 455, tolerance: t},
		"balance":      {start: 465, end: 555, tolerance: t},
		"header_left":  {start: 55, end: 135, tolerance: t},
		"header_value": {start: 175, end: 280, tolerance: t},
	}
}

type positioned struct {
	page int
	word pdfdoc.Word
}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, transactions := parseDocument(text.Layout.Pages)

	kept := make([]Transaction, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.TransactionDate != nil {
			kept = append(kept, transaction)
		}
	}

	statement := Statement{
		Info:             info,
		PDFMetadata:      metadata(text.Layout.Meta, in),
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

func parseDocument(pages []pdfdoc.Page) (BankInfo, []Transaction) {
	cols := defaultColumns()
	info := BankInfo{}
	if len(pages) > 0 {
		parseHeader(pages[0], cols, &info)
	}

	words := flatten(pages)
	start := findTableStart(words)
	if start < 0 {
		return info, nil
	}
	adjustColumns(words, start, cols)

	return info, extractTransactions(words, start, cols)
}

func flatten(pages []pdfdoc.Page) []positioned {
	words := make([]positioned, 0, 4096)
	for _, page := range pages {
		for _, row := range page.Rows {
			for _, word := range row.Words {
				words = append(words, positioned{page: page.Page, word: word})
			}
		}
	}
	return words
}

// parseHeader reads the block above the transaction table on page 1. Account
// number, currency and period are each placed by a different rule: a regex, a
// coordinate band, and a left-to-right scan that starts at the word "BULAN".
func parseHeader(page pdfdoc.Page, cols map[string]*column, info *BankInfo) {
	header := make([]pdfdoc.Word, 0, 64)
	for _, row := range page.Rows {
		for _, word := range row.Words {
			if word.Top < 155 {
				header = append(header, word)
			}
		}
	}
	if len(header) == 0 {
		return
	}

	contents := make(map[float64]string, 8)
	order := make([]float64, 0, 8)
	for _, word := range header {
		if _, exists := contents[word.Top]; !exists {
			order = append(order, word.Top)
		}
		contents[word.Top] += " " + word.Text
	}
	for _, top := range order {
		if match := accountRegex.FindStringSubmatch(contents[top]); match != nil {
			value := strings.TrimSpace(match[1])
			info.AccountNumber = &value
			break
		}
	}

	if info.AccountNumber == nil {
		for _, word := range header {
			text := strings.TrimSpace(word.Text)
			if cols["header_value"].inPosition(word.X0) && word.Top >= 85 && word.Top <= 95 {
				if len(text) >= 10 && isDigits(text) {
					value := text
					info.AccountNumber = &value
					break
				}
			}
		}
	}

	if info.Currency == nil {
		for _, word := range header {
			text := strings.TrimSpace(word.Text)
			if cols["header_value"].inPosition(word.X0) && word.Top >= 102 && word.Top <= 112 {
				if text != "Mata" && text != "Uang" && text != "" {
					value := text
					info.Currency = &value
					break
				}
			}
		}
	}

	if info.Periode == nil {
		sorted := make([]pdfdoc.Word, len(header))
		copy(sorted, header)
		sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].X0 < sorted[j].X0 })

		parts := make([]string, 0, 3)
		foundBulan := false
		for _, word := range sorted {
			if word.Top < 119 || word.Top > 128 {
				continue
			}
			text := strings.TrimSpace(word.Text)
			if strings.ToUpper(text) == "BULAN" {
				foundBulan = true
				continue
			}
			if foundBulan && cols["header_value"].inPosition(word.X0) {
				parts = append(parts, text)
			}
		}
		if len(parts) > 0 {
			value := strings.Join(parts, " ")
			info.Periode = &value
		}
	}
}

// findTableStart returns the index of the word that begins the table header: a
// cluster of at least four column labels within one visual row.
func findTableStart(words []positioned) int {
	for index := range words {
		word := words[index].word
		if word.Top > 200 {
			continue
		}

		nearby := make([]string, 0, 20)
		for offset := index; offset < len(words) && offset < index+20; offset++ {
			candidate := words[offset].word
			if abs(candidate.Top-word.Top) < 10 {
				nearby = append(nearby, strings.ToUpper(candidate.Text))
				continue
			}
			if candidate.Top > word.Top+10 {
				break
			}
		}

		matches := 0
		for _, keyword := range tableKeywords {
			for _, text := range nearby {
				if strings.Contains(text, keyword) {
					matches++
					break
				}
			}
		}
		if matches >= 4 {
			return index
		}
	}
	return -1
}

func adjustColumns(words []positioned, start int, cols map[string]*column) {
	headerTop := words[start].word.Top
	for offset := start; offset < len(words) && offset < start+20; offset++ {
		word := words[offset].word
		if abs(word.Top-headerTop) >= 10 {
			if word.Top > headerTop+10 {
				break
			}
			continue
		}

		text := strings.ToUpper(word.Text)
		switch {
		case strings.Contains(text, "TGL") || strings.Contains(text, "TRANSAKSI"):
			cols["date"].adjust(word.X0)
		case strings.Contains(text, "KETERANGAN"):
			cols["description"].adjust(word.X0)
		case strings.Contains(text, "DEBET"):
			cols["debit"].adjust(word.X0)
		case strings.Contains(text, "KREDIT"):
			cols["credit"].adjust(word.X0)
		case strings.Contains(text, "SALDO") || strings.Contains(text, "JUMLAH"):
			cols["balance"].adjust(word.X0)
		}
	}
}

type rowGroup struct {
	page  int
	top   float64
	words []pdfdoc.Word
}

// groupRows collects consecutive words into visual rows. Consecutive matters:
// the grouping keeps the word order the extractor produced.
func groupRows(words []positioned, start int) []rowGroup {
	groups := make([]rowGroup, 0, 256)
	currentPage := 0
	currentTop := 0.0
	buffer := make([]pdfdoc.Word, 0, 16)

	for index := start; index < len(words); index++ {
		item := words[index]
		if len(buffer) == 0 || item.page != currentPage || abs(item.word.Top-currentTop) > 5 {
			if len(buffer) > 0 {
				groups = append(groups, rowGroup{page: currentPage, top: currentTop, words: buffer})
				buffer = make([]pdfdoc.Word, 0, 16)
			}
			currentPage = item.page
			currentTop = item.word.Top
		}
		buffer = append(buffer, item.word)
	}
	if len(buffer) > 0 {
		groups = append(groups, rowGroup{page: currentPage, top: currentTop, words: buffer})
	}
	return groups
}

func extractTransactions(words []positioned, start int, cols map[string]*column) []Transaction {
	found := make([]*Transaction, 0, 128)
	var current *Transaction

	for _, group := range groupRows(words, start) {
		if group.page > 1 && group.top < 40 {
			continue
		}
		if group.page > 1 && group.top < 170 && isTableHeaderRow(group.words) {
			continue
		}
		if containsPageMark(group.words) {
			continue
		}

		dateFound := false
		var date *string
		dateIndex := -1
		for index, word := range group.words {
			if !cols["date"].inPosition(word.X0) {
				continue
			}
			if parsed, ok := parseDateWord(word.Text); ok {
				date = &parsed
				dateFound = true
				dateIndex = index
				break
			}
		}

		if dateFound {
			if current != nil && current.TransactionDate != nil {
				found = append(found, current)
			}
			current = &Transaction{TransactionDate: date}
			for index, word := range group.words {
				if index == dateIndex {
					continue
				}
				processWord(current, word, cols)
			}
			continue
		}
		if current != nil {
			for _, word := range group.words {
				processWord(current, word, cols)
			}
		}
	}
	if current != nil && current.TransactionDate != nil {
		found = append(found, current)
	}

	kept := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		if transaction.Amount == 0 && transaction.RunningBalance == 0 &&
			strings.TrimSpace(transaction.Description) == "" {
			continue
		}
		if descriptionWords[strings.ToLower(strings.TrimSpace(transaction.Description))] {
			continue
		}
		kept = append(kept, *transaction)
	}
	return kept
}

func processWord(transaction *Transaction, word pdfdoc.Word, cols map[string]*column) {
	text := strings.TrimSpace(word.Text)
	if text == "" {
		return
	}

	if cols["description"].inPosition(word.X0) {
		if transaction.Description != "" {
			transaction.Description += " " + text
		} else {
			transaction.Description = text
		}
		return
	}
	if cols["debit"].inPosition(word.X0) {
		if amount, err := parseAmount(text); err == nil && amount > 0 {
			transaction.Amount = amount
			transaction.IsCredit = false
		}
		return
	}
	if cols["credit"].inPosition(word.X0) {
		if amount, err := parseAmount(text); err == nil && amount > 0 {
			transaction.Amount = amount
			transaction.IsCredit = true
		}
		return
	}
	if cols["balance"].inPosition(word.X0) {
		if balance, err := parseAmount(text); err == nil {
			transaction.RunningBalance = balance
		}
	}
}

// parseAmount reads the Indonesian format: dot thousands, comma decimal.
func parseAmount(text string) (float64, error) {
	if text == "" || text == "-" || text == "0,00" {
		return 0, nil
	}
	cleaned := strings.ReplaceAll(text, ".", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("bpddiy: cannot parse amount %q", text)
	}
	return value, nil
}

// parseDateWord accepts DD-Mon-YYYY. The month lookup is case-sensitive, which
// is what the legacy map did: a statement printing "01-JAN-2026" loses the date
// and with it the transaction.
func parseDateWord(text string) (string, bool) {
	match := dateRegex.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return "", false
	}
	day, err := strconv.Atoi(match[1])
	if err != nil {
		return "", false
	}
	month, exists := indonesianMonths[match[2]]
	if !exists {
		if len(match[2]) >= 3 {
			month, exists = indonesianMonths[match[2][:3]]
		}
	}
	year, err := strconv.Atoi(match[3])
	if err != nil {
		return "", false
	}
	if !exists || year < 2000 || year > 2100 || day < 1 || day > 31 {
		return "", false
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format("2006-01-02T15:04:05"), true
}

func isTableHeaderRow(words []pdfdoc.Word) bool {
	markers := map[string]bool{
		"TGL":        true,
		"TRANSAKSI":  true,
		"KETERANGAN": true,
		"DEBET":      true,
		"KREDIT":     true,
	}
	for _, word := range words {
		if markers[strings.ToUpper(word.Text)] {
			return true
		}
	}
	return false
}

func containsPageMark(words []pdfdoc.Word) bool {
	for _, word := range words {
		if strings.Contains(strings.ToLower(word.Text), "page") {
			return true
		}
	}
	return false
}

func isDigits(text string) bool {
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

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func metadata(meta *pdfdoc.Meta, in scanpipe.Input) *PDFMetadata {
	out := &PDFMetadata{}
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
	return out
}
