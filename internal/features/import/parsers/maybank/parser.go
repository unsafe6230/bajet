package maybank

import (
	"errors"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// Maybank right-aligns every amount. The printed amount edges are exact and
// were measured on the August, September and October 2026 statements: debits
// end at x=315, credits at x=431 and balances at x=573. Matching the right edge
// is what tells a balance apart from a description word that happens to be as
// wide as the column.
const (
	debitEdge   = 315.0
	creditEdge  = 431.0
	balanceEdge = 573.0
)

var (
	dateColumn        = stmt.Column{Start: 15, End: 85}
	descriptionColumn = stmt.Column{Start: 90, End: 300}
)

var (
	dateRegex    = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
	amountRegex  = regexp.MustCompile(`^-?[\d.]+,\d{2}$`)
	periodeRegex = regexp.MustCompile(`(?i)Periode\s+Laporan:\s*(\S+)`)
	cifRegex     = regexp.MustCompile(`(?i)No\s*CIF:\s*(\S+)`)
	accountRegex = regexp.MustCompile(`(?i)Nomor\s+Rekening\s+(\d+)`)
	productRegex = regexp.MustCompile(
		`(?i)Nama\s+Produk/Mata\s+Uang\s+(.+?)(?:\s*/\s*([A-Z]{3}))?$`,
	)
	currencyRegex = regexp.MustCompile(`^[A-Z]{3}$`)
)

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("maybank: source returned no layout")

// Parser implements scanpipe.Direct. The printed dates carry their year, so no
// clock is needed.
type Parser struct{}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, parsed := parseDocument(text.Layout.Pages)

	statement := Statement{
		Info:             info,
		Transactions:     parsed.transactions,
		TransactionCount: len(parsed.transactions),
		OpeningBalance:   parsed.opening,
		ClosingBalance:   parsed.opening,
	}
	if len(parsed.transactions) > 0 {
		statement.ClosingBalance = parsed.transactions[len(parsed.transactions)-1].RunningBalance
	}
	credits := make([]float64, 0, len(parsed.transactions))
	debits := make([]float64, 0, len(parsed.transactions))
	for _, transaction := range parsed.transactions {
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

	// The footer wins over the arithmetic: it is the number printed on the
	// statement the customer reads.
	if parsed.hasOpening {
		statement.OpeningBalance = parsed.opening
	}
	if parsed.hasClosing {
		statement.ClosingBalance = parsed.closing
	}
	if parsed.hasTotalCredit {
		statement.TotalCreditAmount = parsed.totalCredit
	}
	if parsed.hasTotalDebit {
		statement.TotalDebitAmount = parsed.totalDebit
	}
	return statement, nil
}

// parsed is the raw material one document yields. The booleans separate "the
// statement printed zero" from "the statement printed nothing".
type parsed struct {
	transactions   []Transaction
	opening        float64
	hasOpening     bool
	closing        float64
	hasClosing     bool
	totalDebit     float64
	hasTotalDebit  bool
	totalCredit    float64
	hasTotalCredit bool
}

// fragment is one printed description line. The top coordinate is kept so the
// lines can be put back into reading order after they have been attached to
// their transaction.
type fragment struct {
	top  float64
	text string
}

// anchor is a dated row and the fragments collected for it.
type anchor struct {
	index     int
	top       float64
	fragments []fragment
}

func parseDocument(pages []pdfdoc.Page) (BankInfo, parsed) {
	info := parseInfo(pages)
	result := parsed{transactions: make([]Transaction, 0, 64)}

	for _, page := range pages {
		if !isStatementPage(page) {
			continue
		}
		anchors := collectPage(page, &result)
		applyFragments(&result, anchors)
	}

	return info, result
}

// isStatementPage reports whether a page carries the transaction table. The
// first one prints the "DETAIL & MUTASI TRANSAKSI" heading even when the
// statement has no transactions at all.
func isStatementPage(page pdfdoc.Page) bool {
	for _, row := range page.Rows {
		content := strings.ToUpper(strings.TrimSpace(row.Content))
		if strings.Contains(content, "DETAIL & MUTASI TRANSAKSI") {
			return true
		}
		for _, word := range row.Words {
			if dateColumn.InPosition(word.X0) && dateRegex.MatchString(word.Text) {
				return true
			}
		}
	}
	return false
}

// collectPage reads one table page. It appends the dated rows to the statement
// and returns the anchors so description rows can be attached afterwards.
func collectPage(page pdfdoc.Page, result *parsed) []*anchor {
	anchors := make([]*anchor, 0, 32)
	descriptions := make([]fragment, 0, 32)
	seenTotal := false

	for _, row := range page.Rows {
		content := strings.ToUpper(strings.TrimSpace(row.Content))

		if strings.HasPrefix(content, "SALDO AWAL") {
			if value, ok := amountAtEdge(row.Words, balanceEdge); ok {
				result.opening = value
				result.hasOpening = true
			}
			continue
		}
		if strings.HasPrefix(content, "TOTAL") {
			if value, ok := amountAtEdge(row.Words, debitEdge); ok {
				result.totalDebit = math.Abs(value)
				result.hasTotalDebit = true
			}
			if value, ok := amountAtEdge(row.Words, creditEdge); ok {
				result.totalCredit = value
				result.hasTotalCredit = true
			}
			seenTotal = true
			continue
		}
		// The closing balance is printed alone below the total. Reading it only
		// after the total keeps the running balance of the last transaction
		// from being mistaken for it.
		if seenTotal {
			if value, ok := standaloneBalance(row); ok {
				result.closing = value
				result.hasClosing = true
				continue
			}
		}

		if dateIndex, ok := transactionDate(row.Words); ok {
			dateWord := row.Words[dateIndex]
			transaction := Transaction{TransactionDate: parseDate(dateWord.Text)}
			description := make([]string, 0, 4)
			for index, word := range row.Words {
				if index == dateIndex {
					continue
				}
				if amountRegex.MatchString(word.Text) {
					switch {
					case nearEdge(word.X1, debitEdge):
						if value, ok := parseAmount(word.Text); ok {
							transaction.DebitAmount = math.Abs(value)
						}
					case nearEdge(word.X1, creditEdge):
						if value, ok := parseAmount(word.Text); ok {
							transaction.CreditAmount = value
						}
					case nearEdge(word.X1, balanceEdge):
						if value, ok := parseAmount(word.Text); ok {
							transaction.RunningBalance = value
						}
					}
					continue
				}
				if descriptionColumn.InPosition(word.X0) {
					description = append(description, word.Text)
				}
			}

			result.transactions = append(result.transactions, transaction)
			current := &anchor{index: len(result.transactions) - 1, top: dateWord.Top}
			if len(description) > 0 {
				current.fragments = append(current.fragments, fragment{
					top:  dateWord.Top,
					text: strings.Join(description, " "),
				})
			}
			anchors = append(anchors, current)
			continue
		}

		if text, ok := descriptionText(row); ok {
			descriptions = append(descriptions, fragment{top: row.Words[0].Top, text: text})
		}
	}

	// A description line is printed 6.5 points from the dated row it belongs
	// to, while the nearest dated row of the neighbouring transaction is 39.5
	// points away. Nearest therefore separates them without a magic gap, and
	// it still works when a reference wraps onto two lines.
	for _, line := range descriptions {
		var nearest *anchor
		best := math.Inf(1)
		for _, candidate := range anchors {
			if distance := math.Abs(candidate.top - line.top); distance < best {
				best = distance
				nearest = candidate
			}
		}
		if nearest != nil {
			nearest.fragments = append(nearest.fragments, line)
		}
	}
	return anchors
}

// applyFragments writes the collected description lines back in reading order.
func applyFragments(result *parsed, anchors []*anchor) {
	for _, current := range anchors {
		fragments := current.fragments
		sort.SliceStable(fragments, func(i, j int) bool {
			return fragments[i].top < fragments[j].top
		})
		lines := make([]string, 0, len(fragments))
		for _, line := range fragments {
			if text := strings.TrimSpace(line.text); text != "" {
				lines = append(lines, text)
			}
		}
		result.transactions[current.index].Description = strings.Join(lines, "\n")
	}
}

// parseInfo reads the holder, period and CIF from page 1 and the product,
// currency and account number from the first table page.
func parseInfo(pages []pdfdoc.Page) BankInfo {
	info := BankInfo{}
	if len(pages) > 0 {
		for _, row := range pages[0].Rows {
			content := strings.TrimSpace(row.Content)
			if info.Periode == nil {
				if match := periodeRegex.FindStringSubmatch(content); match != nil {
					value := match[1]
					info.Periode = &value
				}
			}
			if info.CIF == nil {
				if match := cifRegex.FindStringSubmatch(content); match != nil {
					value := match[1]
					info.CIF = &value
				}
			}
			if info.CustomerName == nil {
				if name, ok := customerName(row); ok {
					value := name
					info.CustomerName = &value
				}
			}
		}
	}

	for _, page := range pages {
		for _, row := range page.Rows {
			content := strings.TrimSpace(row.Content)
			if info.AccountNumber == nil {
				if match := accountRegex.FindStringSubmatch(content); match != nil {
					value := match[1]
					info.AccountNumber = &value
				}
			}
			if info.Product == nil {
				if match := productRegex.FindStringSubmatch(content); match != nil {
					product := strings.TrimSpace(match[1])
					info.Product = &product
					if match[2] != "" {
						currency := match[2]
						info.Currency = &currency
					}
				}
			}
			if info.Currency == nil && currencyRegex.MatchString(content) {
				value := content
				info.Currency = &value
			}
		}
		if info.AccountNumber != nil && info.Product != nil && info.Currency != nil {
			break
		}
	}
	return info
}

// customerName reads the holder line. It is the first left-column row above the
// address, which is the only row in that column without a house number.
func customerName(row pdfdoc.Row) (string, bool) {
	if len(row.Words) < 2 || row.Words[0].X0 > 20 {
		return "", false
	}
	if row.Words[len(row.Words)-1].X1 > 220 {
		return "", false
	}
	text := strings.TrimSpace(row.Content)
	if text == "" || strings.ContainsAny(text, "0123456789") {
		return "", false
	}
	return text, true
}

// transactionDate finds the dated word of a transaction row. The date is always
// the first token, but matching by column rather than position survives a row
// that was grouped with a leading description.
func transactionDate(words []pdfdoc.Word) (int, bool) {
	for index, word := range words {
		if dateColumn.InPosition(word.X0) && dateRegex.MatchString(word.Text) {
			return index, true
		}
	}
	return 0, false
}

// descriptionText recognises a row that only carries description, and rejects
// the table header, the page footer and the summary labels.
func descriptionText(row pdfdoc.Row) (string, bool) {
	if len(row.Words) == 0 {
		return "", false
	}
	if row.Words[0].X0 < 90 || row.Words[0].X0 > 170 {
		return "", false
	}
	content := strings.ToUpper(strings.TrimSpace(row.Content))
	if strings.Contains(content, "KETERANGAN") &&
		(strings.Contains(content, "DEBET") || strings.Contains(content, "KREDIT")) {
		return "", false
	}
	if strings.Contains(content, "HALAMAN") {
		return "", false
	}

	parts := make([]string, 0, len(row.Words))
	for _, word := range row.Words {
		if descriptionColumn.InPosition(word.X0) {
			parts = append(parts, word.Text)
		}
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, " "), true
}

// standaloneBalance recognises the closing balance row: one amount, printed in
// the balance column.
func standaloneBalance(row pdfdoc.Row) (float64, bool) {
	if len(row.Words) != 1 {
		return 0, false
	}
	word := row.Words[0]
	if !amountRegex.MatchString(word.Text) || !nearEdge(word.X1, balanceEdge) {
		return 0, false
	}
	return parseAmount(word.Text)
}

// amountAtEdge returns the amount whose right edge is printed at the given
// column.
func amountAtEdge(words []pdfdoc.Word, edge float64) (float64, bool) {
	for _, word := range words {
		if !amountRegex.MatchString(word.Text) || !nearEdge(word.X1, edge) {
			continue
		}
		if value, ok := parseAmount(word.Text); ok {
			return value, true
		}
	}
	return 0, false
}

func nearEdge(x1, edge float64) bool {
	return math.Abs(x1-edge) <= 2
}

func parseDate(text string) *string {
	parsed, err := time.Parse("02/01/2006", text)
	if err != nil {
		return nil
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted
}

// parseAmount removes the thousand separator: Maybank prints "1.500.000,50".
func parseAmount(text string) (float64, bool) {
	cleaned := strings.ReplaceAll(text, ".", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
