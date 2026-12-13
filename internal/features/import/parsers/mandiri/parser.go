package mandiri

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

var (
	// ErrNoLayout means the source returned plain text. Every Mandiri template
	// is read from columns, so there is nothing to parse without coordinates.
	ErrNoLayout = errors.New("mandiri: statement needs word coordinates, got plain text")
	// ErrUnknownTemplate means page 1 matched none of the three layouts. The
	// legacy service answered this by prompting the model with the page text.
	ErrUnknownTemplate = errors.New("mandiri: page 1 matches no known template")
	// ErrEmpty is returned when the sidecar produced pages but no text at all.
	ErrEmpty = errors.New("mandiri: no text could be extracted from the PDF")
)

// Parser implements scanpipe.Parser and scanpipe.Direct. System, Prompt and
// Decode exist only because the runner takes a Parser; the statements are read
// by Result, and reaching the prompt path would mean a wiring mistake.
type Parser struct {
	// Clock supplies the year for the consolidated template, which prints
	// "DD/MM" without one and falls back to the current year when the period is
	// missing.
	Clock clock.Clock
}

func (Parser) System() string { return "" }

func (Parser) Prompt(scanpipe.Text) string { return "" }

func (Parser) Decode(string) (any, error) {
	return nil, errors.New("mandiri: statements are parsed from the layout, not prompted")
}

// Result implements scanpipe.Direct.
func (p Parser) Result(text scanpipe.Text, in scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	pages := text.Layout.Pages
	if len(pages) == 0 {
		return nil, ErrEmpty
	}
	pageTexts := plainPages(pages)
	if strings.TrimSpace(strings.Join(pageTexts, "")) == "" {
		return nil, ErrEmpty
	}

	template := classify(pageTexts[0])
	var (
		info         BankInfo
		transactions []Transaction
	)
	switch template {
	case TemplateKopra:
		info, transactions = parseKopra(pages)
	case TemplateEStatement:
		info, transactions = parseEStatement(pages)
	case TemplateConsolidated:
		info = parseConsolidatedInfo(pages)
		transactions = parseConsolidated(pages, p.clockYear(info.Periode))
	default:
		return nil, ErrUnknownTemplate
	}

	statement := Statement{
		Info:         info,
		PDFMetadata:  metadata(text.Layout.Meta, in, template),
		Transactions: buildTransactions(transactions),
	}
	statement.TransactionCount = len(statement.Transactions)
	if len(statement.Transactions) > 0 {
		first := statement.Transactions[0]
		statement.OpeningBalance = first.RunningBalance
		if first.IsCredit {
			statement.OpeningBalance -= first.Amount
		} else {
			statement.OpeningBalance += first.Amount
		}
		statement.ClosingBalance = statement.Transactions[len(statement.Transactions)-1].RunningBalance
	}

	credits := make([]float64, 0, len(statement.Transactions))
	debits := make([]float64, 0, len(statement.Transactions))
	for _, transaction := range statement.Transactions {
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

// buildTransactions drops the rows without a date and orders the rest, oldest
// first. A row without a date is a fragment the parser could not attach.
func buildTransactions(transactions []Transaction) []Transaction {
	kept := make([]Transaction, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.TransactionDate != nil {
			kept = append(kept, transaction)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		return *kept[i].TransactionDate < *kept[j].TransactionDate
	})
	return kept
}

// classify names the layout from page 1 text. The keyword order matters: Kopra
// notes also mention "account statement", so Kopra is tested before the
// consolidated template that its own banner uses.
func classify(page1 string) TemplateType {
	lower := strings.ToLower(page1)
	heuristics := []struct {
		keywords []string
		template TemplateType
	}{
		{[]string{"account statement", "kopra by mandiri", "account no."}, TemplateKopra},
		{[]string{"e-statement", "menara mandiri"}, TemplateEStatement},
		{[]string{"rekening koran", "statement of account"}, TemplateConsolidated},
	}
	for _, heuristic := range heuristics {
		if containsAll(lower, heuristic.keywords) {
			return heuristic.template
		}
	}
	return TemplateUnknown
}

func containsAll(haystack string, needles []string) bool {
	for _, needle := range needles {
		if !strings.Contains(haystack, needle) {
			return false
		}
	}
	return true
}

// plainPages flattens each page to the lines the classifier and the header
// regexes read. Empty rows are dropped because they carry no text, only height.
func plainPages(pages []pdfdoc.Page) []string {
	texts := make([]string, 0, len(pages))
	for _, page := range pages {
		lines := make([]string, 0, len(page.Rows))
		for _, row := range page.Rows {
			if content := strings.TrimSpace(row.Content); content != "" {
				lines = append(lines, content)
			}
		}
		texts = append(texts, strings.Join(lines, "\n"))
	}
	return texts
}

// idMonths is the Indonesian month table the two older templates print.
var idMonths = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "mei": 5, "may": 5, "jun": 6,
	"jul": 7, "agu": 8, "aug": 8, "sep": 9, "okt": 10, "oct": 10, "nov": 11,
	"des": 12, "dec": 12,
}

func monthNumber(text string) (int, bool) {
	key := strings.ToLower(text)
	if month, ok := idMonths[key]; ok {
		return month, true
	}
	if len(key) >= 3 {
		if month, ok := idMonths[key[:3]]; ok {
			return month, true
		}
	}
	return 0, false
}

// formatDate matches the legacy datetime JSON, which pydantic writes with a
// zero time component.
func formatDate(year, month, day int) string {
	return timeDate(year, month, day).Format("2006-01-02T15:04:05")
}

func timeDate(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func wordsInColumn(words []pdfdoc.Word, column stmt.Column) []pdfdoc.Word {
	kept := make([]pdfdoc.Word, 0, len(words))
	for _, word := range words {
		if column.InPosition(word.X0) {
			kept = append(kept, word)
		}
	}
	return kept
}

func joinWords(words []pdfdoc.Word) string {
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, word.Text)
	}
	return strings.Join(parts, " ")
}

func description(words []pdfdoc.Word, column stmt.Column) string {
	return strings.TrimSpace(joinWords(wordsInColumn(words, column)))
}

// parseThousands reads "1,234,567.89", the format the Kopra template prints.
func parseThousands(text string) float64 {
	value, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	if err != nil {
		return 0
	}
	return value
}

// parseIndonesian reads "1.234.567,89", the format the e-Statement template
// prints.
func parseIndonesian(text string) float64 {
	cleaned := strings.ReplaceAll(strings.ReplaceAll(text, ".", ""), ",", ".")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return value
}

func metadata(meta *pdfdoc.Meta, in scanpipe.Input, template TemplateType) *PDFMetadata {
	out := &PDFMetadata{}
	size := in.Size
	out.FileSizeBytes = &size
	hash := in.ID
	out.FileHashSHA1 = &hash
	name := string(template)
	out.TemplateType = &name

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
