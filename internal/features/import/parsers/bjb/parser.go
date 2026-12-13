package bjb

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// BJB right-aligns every amount, so the columns are matched on the right edge
// of a word (x1) instead of the left. The edges are the printed edges measured
// on the August 2026 "Account Activity" statement.
const (
	debitEdge   = 425.0
	creditEdge  = 495.0
	balanceEdge = 565.0
)

var (
	// The posting and effective dates are named-month columns. Their ranges are
	// the x positions of the printed day inside each column; the month and year
	// follow immediately to the right.
	postingDateColumn   = stmt.Column{Start: 60, End: 110}
	effectiveDateColumn = stmt.Column{Start: 130, End: 180}
	descriptionColumn   = stmt.Column{Start: 190, End: 365}
)

var (
	dayRegex    = regexp.MustCompile(`^\d{1,2}$`)
	yearRegex   = regexp.MustCompile(`^\d{4}$`)
	monthRegex  = regexp.MustCompile(`(?i)^[a-z]{3,9}$`)
	amountRegex = regexp.MustCompile(`^[\d,]+\.\d{2}$`)
)

// months maps the printed month names to the canonical three-letter spelling
// time.Parse wants. BJB prints English month names, but the Indonesian ones are
// listed too because the same generator is used by other banks.
var months = map[string]string{
	"jan": "Jan", "januari": "Jan",
	"feb": "Feb", "februari": "Feb",
	"mar": "Mar", "maret": "Mar",
	"apr": "Apr", "april": "Apr",
	"may": "May", "mei": "May",
	"jun": "Jun", "juni": "Jun",
	"jul": "Jul", "juli": "Jul",
	"aug": "Aug", "agu": "Aug", "agustus": "Aug",
	"sep": "Sep", "september": "Sep",
	"oct": "Oct", "okt": "Oct", "oktober": "Oct",
	"nov": "Nov", "november": "Nov",
	"dec": "Dec", "des": "Dec", "desember": "Dec",
}

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("bjb: source returned no layout")

// Parser implements scanpipe.Direct.
type Parser struct{}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, parsed := parseDocument(text.Layout.Pages)

	opening := parsed.opening
	if !parsed.hasOpening && len(parsed.transactions) > 0 {
		// BJB prints no opening-balance row, so the first running balance has to
		// give it back. The arithmetic is exact: balance - credit + debit.
		first := parsed.transactions[0]
		opening = first.RunningBalance - first.CreditAmount + first.DebitAmount
	}

	statement := Statement{
		Info:             info,
		Transactions:     parsed.transactions,
		TransactionCount: len(parsed.transactions),
		OpeningBalance:   opening,
		ClosingBalance:   opening,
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

	if parsed.hasOpening {
		statement.OpeningBalance = parsed.opening
	}
	return statement, nil
}

// parsed is the raw material one document yields. The boolean separates "the
// statement printed zero" from "the statement printed nothing".
type parsed struct {
	transactions []Transaction
	opening      float64
	hasOpening   bool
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
		anchors := collectPage(page, &result)
		applyFragments(&result, anchors)
	}

	return info, result
}

// collectPage reads one table page. It appends the dated rows to the statement
// and returns the anchors so description rows can be attached afterwards.
func collectPage(page pdfdoc.Page, result *parsed) []*anchor {
	anchors := make([]*anchor, 0, 32)
	descriptions := make([]fragment, 0, 32)
	afterHeader := false

	for _, row := range page.Rows {
		if len(row.Words) == 0 {
			continue
		}
		if isTableHeader(row) {
			afterHeader = true
			continue
		}
		if !afterHeader {
			continue
		}
		content := strings.ToUpper(strings.TrimSpace(row.Content))

		if strings.HasPrefix(content, "SALDO AWAL") {
			if value, ok := amountAtEdge(row.Words, balanceEdge); ok {
				result.opening = value
				result.hasOpening = true
			}
			continue
		}

		if dateIndex, date, consumed, ok := findDate(row.Words, 0, postingDateColumn); ok {
			transaction := Transaction{TransactionDate: date}
			if _, valueDate, next, found := findDate(
				row.Words,
				consumed,
				effectiveDateColumn,
			); found {
				transaction.ValueDate = valueDate
				consumed = next
			}

			description := make([]string, 0, 4)
			for _, word := range row.Words[consumed:] {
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
			current := &anchor{index: len(result.transactions) - 1, top: row.Words[dateIndex].Top}
			if len(description) > 0 {
				current.fragments = append(current.fragments, fragment{
					top:  current.top,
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

	// A description line is printed about 4-8 points from the dated row it
	// belongs to, while the nearest dated row of the neighbouring transaction
	// is 30 points away. Nearest therefore separates them without a magic gap,
	// and it still works when a reference wraps onto two lines.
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

// isTableHeader recognises the row that opens the transaction table. It is
// reprinted on every page, which is what keeps the header block on page 1 -
// whose Period row also carries two dates - out of the transaction list.
func isTableHeader(row pdfdoc.Row) bool {
	content := row.Content
	return strings.Contains(content, "Posting Date") && strings.Contains(content, "Balance")
}

// applyFragments writes the collected description lines back in printed order.
func applyFragments(result *parsed, anchors []*anchor) {
	for _, current := range anchors {
		fragments := current.fragments
		sortFragments(fragments)
		lines := make([]string, 0, len(fragments))
		for _, line := range fragments {
			if text := strings.TrimSpace(line.text); text != "" {
				lines = append(lines, text)
			}
		}
		result.transactions[current.index].Description = strings.Join(lines, "\n")
	}
}

// sortFragments orders by top without pulling in sort for a handful of lines.
func sortFragments(fragments []fragment) {
	for i := 1; i < len(fragments); i++ {
		for j := i; j > 0 && fragments[j].top < fragments[j-1].top; j-- {
			fragments[j], fragments[j-1] = fragments[j-1], fragments[j]
		}
	}
}

// parseInfo reads the header block, which is laid out in two columns on page 1:
// labels and values on the left, the customer address on the right.
func parseInfo(pages []pdfdoc.Page) BankInfo {
	info := BankInfo{}
	if len(pages) == 0 {
		return info
	}
	addressLines := make([]string, 0, 4)

	for _, row := range pages[0].Rows {
		if len(row.Words) == 0 {
			continue
		}
		if strings.Contains(row.Content, "Posting Date") {
			break
		}

		label := row.Words[0].Text
		values := leftValues(row.Words)
		switch label {
		case "Period":
			if value := strings.Join(values, " "); value != "" {
				info.Periode = &value
			}
		case "Corporate":
			if value := strings.Join(values, " "); value != "" {
				info.CustomerName = &value
			}
		case "Account":
			account, name := splitAccount(strings.Join(values, " "))
			if account != "" {
				info.AccountNumber = &account
			}
			if name != "" {
				info.AccountName = &name
			}
		case "Product":
			if value := strings.Join(values, " "); value != "" {
				info.Product = &value
			}
		case "Branch":
			if value := strings.Join(values, " "); value != "" {
				info.Branch = &value
			}
		case "Currency":
			if value := strings.Join(values, " "); value != "" {
				info.Currency = &value
			}
		case "Print":
			if len(values) >= 3 {
				if date, ok := parseDateWords(values[0], values[1], values[2]); ok {
					info.ReportDate = date
				}
			}
		}

		if right := rightValues(row.Words); len(right) > 0 {
			addressLines = append(addressLines, strings.Join(right, " "))
		}
	}

	if len(addressLines) > 0 {
		address := strings.Join(addressLines, "\n")
		info.CustomerAddress = &address
	}
	return info
}

// leftValues are the words in the value column of the header block. The right
// address column starts at x=340, so keeping x1 below that leaves it out.
func leftValues(words []pdfdoc.Word) []string {
	values := make([]string, 0, 8)
	for _, word := range words {
		if word.X0 >= 100 && word.X1 <= 330 {
			values = append(values, word.Text)
		}
	}
	return values
}

// rightValues are the words in the address column.
func rightValues(words []pdfdoc.Word) []string {
	values := make([]string, 0, 8)
	for _, word := range words {
		if word.X0 >= 400 {
			values = append(values, word.Text)
		}
	}
	return values
}

// splitAccount turns "0072471067001 - BPR SARASWATI E" into its number and the
// printed account name. A statement without the hyphen still yields a number.
func splitAccount(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	parts := strings.SplitN(value, " - ", 2)
	account := strings.TrimSpace(parts[0])
	if !strings.ContainsAny(account, "0123456789") {
		return "", ""
	}
	if len(parts) == 2 {
		return account, strings.TrimSpace(parts[1])
	}
	return account, ""
}

// findDate reads the three printed words of a date and returns the index it
// started at, the parsed timestamp, and the index after the year.
func findDate(words []pdfdoc.Word, from int, column stmt.Column) (int, *string, int, bool) {
	for index := from; index+2 < len(words); index++ {
		if !column.InPosition(words[index].X0) || !dayRegex.MatchString(words[index].Text) {
			continue
		}
		if !monthRegex.MatchString(words[index+1].Text) ||
			!yearRegex.MatchString(words[index+2].Text) {
			continue
		}
		date, ok := parseDateWords(words[index].Text, words[index+1].Text, words[index+2].Text)
		if !ok {
			continue
		}
		return index, date, index + 3, true
	}
	return 0, nil, from, false
}

// parseDateWords maps a printed day/month/year to the timestamp shape every
// statement slice emits, so a client can compare two banks without a parser.
func parseDateWords(day, month, year string) (*string, bool) {
	canonical, ok := months[strings.ToLower(strings.TrimSpace(month))]
	if !ok {
		return nil, false
	}
	parsed, err := time.Parse(
		"02 Jan 2006",
		strings.TrimSpace(day)+" "+canonical+" "+strings.TrimSpace(year),
	)
	if err != nil {
		return nil, false
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted, true
}

// descriptionText recognises a row that only carries description, and rejects
// the table header, the page footer and the stray page-number row.
func descriptionText(row pdfdoc.Row) (string, bool) {
	if len(row.Words) == 0 {
		return "", false
	}
	if !descriptionColumn.InPosition(row.Words[0].X0) {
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

// amountAtEdge reads the amount printed against one column edge. It is used for
// the optional "Saldo Awal" row so the opening balance is never guessed when
// the statement prints it.
func amountAtEdge(words []pdfdoc.Word, edge float64) (float64, bool) {
	for _, word := range words {
		if nearEdge(word.X1, edge) {
			if value, ok := parseAmount(word.Text); ok {
				return value, true
			}
		}
	}
	return 0, false
}

// nearEdge allows the point of slack between the printed amount edges.
func nearEdge(x, edge float64) bool {
	return math.Abs(x-edge) <= 2.5
}

// parseAmount strips the thousand separator: "10,000,000,000.00" is ten
// billion, not ten.
func parseAmount(text string) (float64, bool) {
	normalised := strings.ReplaceAll(text, ",", "")
	value, err := strconv.ParseFloat(strings.TrimSpace(normalised), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
