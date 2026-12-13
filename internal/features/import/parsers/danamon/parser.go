package danamon

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// Column x ranges, copied from the legacy parser. Unlike BCA these are compared
// without a tolerance, exactly as the legacy Column class did.
var (
	dateColumn        = stmt.Column{Start: 15, End: 45}
	descriptionColumn = stmt.Column{Start: 80, End: 260}
	debitColumn       = stmt.Column{Start: 260, End: 350}
	creditColumn      = stmt.Column{Start: 350, End: 445}
	balanceColumn     = stmt.Column{Start: 445, End: 515}
)

var (
	dateRegex          = regexp.MustCompile(`^\d{2}/\d{2}$`)
	nasabahRegex       = regexp.MustCompile(`(?i)no\.?\s*nasabah\s*:\s*(\d+)`)
	branchRegex        = regexp.MustCompile(`(?i)cabang\s*:\s*(.+?)(?:\s+periode.*)?$`)
	periodeRegex       = regexp.MustCompile(`(?i)(\d{1,2}\s*-\s*\d{1,2}\s+\w+\s+\d{4})`)
	accountNumberRegex = regexp.MustCompile(`^[A-Z]{2,4}-\d+$`)
	yearRegex          = regexp.MustCompile(`(\d{4})`)

	// The inquiry form prints its header labels in English and its dates as
	// "05 Aug 2026" rather than "05/08", so it needs its own labels.
	inquiryAccountRegex  = regexp.MustCompile(`(?i)^account\s+number\s*:\s*(\S+)`)
	inquiryNameRegex     = regexp.MustCompile(`(?i)\bname\s*:\s*(.+?)(?:\s+print\s+date\b|$)`)
	inquiryPeriodRegex   = regexp.MustCompile(`(?i)\bperiod\s*:\s*(.+)$`)
	inquiryCurrencyRegex = regexp.MustCompile(`(?i)^currency\s*:\s*(\w+)`)
	inquiryOpeningRegex  = regexp.MustCompile(`(?i)^opening\s+balance\s*:\s*([\d.,]+)`)
	inquiryDayRegex      = regexp.MustCompile(`^\d{1,2}$`)
	inquiryMonthRegex    = regexp.MustCompile(`(?i)^[a-z]{3,}$`)
)

// tableHeader is the row that switches the parser into the transaction table.
// It is re-detected on every page, which is what makes a multi-page statement
// produce every transaction rather than only page 1.
const tableHeader = "KETERANGAN DEBIT KREDIT SALDO"

// form is the printed statement form. Danamon sends both the account summary
// with dd/mm dates and the "Transaction Inquiry Report" with named months;
// they share a document type but not a table.
type form int

const (
	formLegacy form = iota
	formInquiry
)

// inquiryColumns are the right edges of the three amount columns, read from the
// header row of the page. The inquiry form right-aligns every amount, so the
// edge is what tells debit from credit and balance.
type inquiryColumns struct {
	description float64
	debit       float64
	credit      float64
	balance     float64
}

// ErrNoLayout means the source returned plain text, which cannot carry the
// column positions a statement needs.
var ErrNoLayout = errors.New("danamon: source returned no layout")

// Parser implements scanpipe.Direct. The year fallback needs a clock because
// the legacy parser fell back to "the current year" when the period label was
// missing; feature code does not call time.Now.
type Parser struct {
	Clock clock.Clock
}

func (p Parser) now() time.Time {
	if p.Clock == nil {
		return clock.Wall().Now()
	}
	return p.Clock.Now()
}

// Result implements scanpipe.Direct.
func (p Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	if text.Layout == nil {
		return nil, ErrNoLayout
	}
	info, transactions, opening := parseDocument(text.Layout.Pages, p.now())

	statement := Statement{
		Info:             info,
		Transactions:     transactions,
		TransactionCount: len(transactions),
		OpeningBalance:   opening,
		ClosingBalance:   opening,
	}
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
	return statement, nil
}

// parseDocument walks the pages in reading order.
//
// Transactions are held as pointers because the legacy parser appends the
// object to the result and then keeps mutating it from the continuation rows
// that follow; a copy would lose every description fragment after the date row.
func parseDocument(pages []pdfdoc.Page, now time.Time) (BankInfo, []Transaction, float64) {
	info := BankInfo{}
	opening := 0.0
	found := make([]*Transaction, 0, 64)
	positions := make([]rowPosition, 0, 64)
	fragments := make([]descriptionFragment, 0, 64)
	var current *Transaction
	activeForm := formLegacy
	sawInquiry := false
	var columns inquiryColumns

	expectProduct := false
	expectAccountNumber := false
	expectCustomerName := false

	for pageIndex, page := range pages {
		afterHeader := false
		for _, row := range page.Rows {
			content := strings.TrimSpace(row.Content)

			if afterHeader {
				if activeForm == formLegacy && opening == 0 {
					if value, ok := parseOpeningBalance(row.Words); ok {
						opening = value
					}
				}
				if activeForm == formInquiry {
					// The inquiry form centres a wrapped description cell on
					// its transaction row, so text printed above the row is
					// extracted before it. Collect the fragments and attach
					// them by vertical distance once every row is known.
					isNew, next, stop := ingestInquiry(row.Words, columns)
					switch {
					case isNew && next != nil:
						found = append(found, next)
						positions = append(
							positions,
							rowPosition{page: pageIndex, top: row.Words[0].Top},
						)
					case !isNew && !stop:
						fragments = append(
							fragments,
							inquiryFragments(pageIndex, row.Words, columns)...)
					}
					if stop {
						break
					}
					continue
				}
				isNew, next, stop := ingest(current, row.Words, &info, now)
				if isNew && next != nil {
					found = append(found, next)
				}
				current = next
				if stop {
					break
				}
				continue
			}

			if content == "RINCIAN TRANSAKSI" {
				expectProduct = true
				continue
			}
			if expectProduct && info.Product == nil {
				product := content
				info.Product = &product
				expectProduct = false
				expectAccountNumber = true
				continue
			}
			if expectAccountNumber && info.AccountNumber == nil {
				if accountNumberRegex.MatchString(content) {
					account := content
					info.AccountNumber = &account
				}
				expectAccountNumber = false
				continue
			}
			if expectCustomerName && info.CustomerName == nil {
				if content != "" {
					name := content
					info.CustomerName = &name
				}
				expectCustomerName = false
			}

			if match := nasabahRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.NasabahNumber == nil {
				number := match[1]
				info.NasabahNumber = &number
			}
			if match := branchRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.Branch == nil {
				branch := strings.TrimSpace(match[1])
				info.Branch = &branch
				expectCustomerName = true
			}
			if match := periodeRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.Periode == nil {
				periode := strings.TrimSpace(match[1])
				info.Periode = &periode
			}

			// The inquiry form scatters the same header fields over its own
			// labels. Reading them unconditionally leaves the legacy form
			// untouched because it never prints these labels.
			if match := inquiryAccountRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.AccountNumber == nil {
				account := strings.TrimSpace(match[1])
				info.AccountNumber = &account
			}
			if match := inquiryNameRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.CustomerName == nil {
				name := strings.TrimSpace(match[1])
				info.CustomerName = &name
			}
			if match := inquiryPeriodRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.Periode == nil {
				periode := strings.TrimSpace(match[1])
				info.Periode = &periode
			}
			if match := inquiryCurrencyRegex.FindStringSubmatch(
				content,
			); match != nil &&
				info.Currency == nil {
				currency := strings.TrimSpace(match[1])
				info.Currency = &currency
			}
			if match := inquiryOpeningRegex.FindStringSubmatch(
				content,
			); match != nil &&
				opening == 0 {
				if value, ok := parseInquiryAmount(match[1]); ok {
					opening = value
				}
			}

			switch {
			case strings.ToUpper(content) == tableHeader:
				afterHeader = true
				activeForm = formLegacy
			case isInquiryTableHeader(content):
				afterHeader = true
				activeForm = formInquiry
				sawInquiry = true
				columns = readInquiryColumns(row.Words)
			}
		}
	}

	if sawInquiry {
		attachFragments(found, positions, fragments)
	}

	transactions := make([]Transaction, 0, len(found))
	for _, transaction := range found {
		transactions = append(transactions, *transaction)
	}
	return info, transactions, opening
}

// isInquiryTableHeader tolerates the extra spaces a reader may introduce
// between labels while still requiring both ends of the header.
func isInquiryTableHeader(content string) bool {
	return strings.HasPrefix(content, "Posting Date") && strings.HasSuffix(content, "Balance")
}

// parseOpeningBalance reads the "SALDO BULAN LALU" row that precedes the table.
func parseOpeningBalance(words []pdfdoc.Word) (float64, bool) {
	if len(words) < 3 {
		return 0, false
	}
	if words[0].Text != "SALDO" || words[1].Text != "BULAN" || words[2].Text != "LALU" {
		return 0, false
	}
	last := words[len(words)-1]
	if !balanceColumn.InPosition(last.X0) {
		return 0, false
	}
	return parseAmount(last.Text)
}

// ingest decides whether a row starts a transaction and merges every other row
// into the current one.
func ingest(
	previous *Transaction,
	words []pdfdoc.Word,
	info *BankInfo,
	now time.Time,
) (bool, *Transaction, bool) {
	if len(words) == 0 {
		return false, previous, false
	}
	if strings.EqualFold(words[0].Text, "TOTAL") {
		return false, previous, true
	}
	if len(words) >= 3 && words[0].Text == "SALDO" && words[1].Text == "BULAN" &&
		words[2].Text == "LALU" {
		if info.Currency == nil {
			currency := "IDR"
			info.Currency = &currency
		}
		return false, previous, false
	}

	first := words[0]
	hasDate := dateRegex.MatchString(first.Text) && dateColumn.InPosition(first.X0)
	if !hasDate {
		if previous != nil {
			readSupplementary(previous, words)
		}
		return false, previous, false
	}

	year := resolveYear(*info, now)
	transaction := &Transaction{
		TransactionDate: parseDate(first.Text, year),
	}
	remaining := words[1:]
	if len(remaining) > 0 && dateRegex.MatchString(remaining[0].Text) {
		transaction.ValueDate = parseDate(remaining[0].Text, year)
		remaining = remaining[1:]
	}
	readSupplementary(transaction, remaining)
	return true, transaction, false
}

// readSupplementary sorts the remaining words into the column they were printed
// in. A word that lands in no column is dropped, as in the legacy parser.
func readSupplementary(transaction *Transaction, words []pdfdoc.Word) bool {
	for _, word := range words {
		switch {
		case descriptionColumn.InPosition(word.X0):
			if transaction.Description == "" {
				transaction.Description = word.Text
			} else {
				transaction.Description += " " + word.Text
			}
		case debitColumn.InPosition(word.X0):
			if value, ok := parseAmount(word.Text); ok {
				transaction.DebitAmount = value
			}
		case creditColumn.InPosition(word.X0):
			if value, ok := parseAmount(word.Text); ok {
				transaction.CreditAmount = value
			}
		case balanceColumn.InPosition(word.X0):
			if value, ok := parseAmount(word.Text); ok {
				transaction.RunningBalance = value
			}
		}
	}
	return false
}

// readInquiryColumns takes the right edge of each amount label. The printed
// amounts end one point inside those edges, hence the tolerance in
// readInquirySupplementary.
func readInquiryColumns(words []pdfdoc.Word) inquiryColumns {
	columns := inquiryColumns{}
	for _, word := range words {
		switch strings.ToLower(word.Text) {
		case "description":
			columns.description = word.X0
		case "debit":
			columns.debit = word.X1
		case "credit":
			columns.credit = word.X1
		case "balance":
			columns.balance = word.X1
		}
	}
	return columns
}

// ingestInquiry starts a transaction from a row whose first words are the
// posting date, followed by the value date, branch, reference and description.
func ingestInquiry(words []pdfdoc.Word, columns inquiryColumns) (bool, *Transaction, bool) {
	if len(words) == 0 {
		return false, nil, false
	}
	if strings.EqualFold(words[0].Text, "Total") {
		return false, nil, true
	}
	date, consumed, ok := parseInquiryDate(words, 80)
	if !ok {
		return false, nil, false
	}

	transaction := &Transaction{TransactionDate: date}
	remaining := words[consumed:]
	if valueDate, valueConsumed, ok := parseInquiryDate(remaining, 150); ok {
		transaction.ValueDate = valueDate
		remaining = remaining[valueConsumed:]
	}
	readInquirySupplementary(transaction, remaining, columns)
	return true, transaction, false
}

// rowPosition is where a row sat. Top coordinates restart on every page, so
// the page number has to travel with them.
type rowPosition struct {
	page int
	top  float64
}

// descriptionFragment is one printed description row and where it sat, so it
// can be attached to the transaction it was vertically centred on.
type descriptionFragment struct {
	rowPosition
	text string
}

// inquiryFragments returns the description words of a row that did not start a
// transaction.
func inquiryFragments(page int, words []pdfdoc.Word, columns inquiryColumns) []descriptionFragment {
	if len(words) == 0 || columns.description == 0 {
		return nil
	}
	parts := make([]string, 0, len(words))
	for _, word := range words {
		if word.X0 >= columns.description-8 {
			parts = append(parts, word.Text)
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return []descriptionFragment{
		{rowPosition: rowPosition{page: page, top: words[0].Top}, text: strings.Join(parts, " ")},
	}
}

// attachFragments glues each description row to the transaction on the same
// page whose row is vertically closest, keeping printed order. A fragment above
// the row is a prefix, one below is a suffix; the inline description stays in
// the middle.
func attachFragments(
	found []*Transaction,
	positions []rowPosition,
	fragments []descriptionFragment,
) {
	if len(found) == 0 {
		return
	}
	grouped := make([][]descriptionFragment, len(found))
	for _, fragment := range fragments {
		nearest := -1
		best := 0.0
		for index, position := range positions {
			if position.page != fragment.page {
				continue
			}
			distance := math.Abs(position.top - fragment.top)
			if nearest == -1 || distance < best {
				best = distance
				nearest = index
			}
		}
		if nearest >= 0 {
			grouped[nearest] = append(grouped[nearest], fragment)
		}
	}
	for index, transaction := range found {
		prefix := make([]string, 0, len(grouped[index]))
		suffix := make([]string, 0, len(grouped[index]))
		for _, fragment := range grouped[index] {
			if fragment.top < positions[index].top {
				prefix = append(prefix, fragment.text)
			} else {
				suffix = append(suffix, fragment.text)
			}
		}
		parts := make([]string, 0, len(prefix)+1+len(suffix))
		parts = append(parts, prefix...)
		if transaction.Description != "" {
			parts = append(parts, transaction.Description)
		}
		parts = append(parts, suffix...)
		transaction.Description = strings.Join(parts, " ")
	}
}

// parseInquiryDate reads "05 Aug 2026" and returns the words it consumed.
func parseInquiryDate(words []pdfdoc.Word, limit float64) (*string, int, bool) {
	if len(words) < 3 {
		return nil, 0, false
	}
	if words[0].X0 > limit || !inquiryDayRegex.MatchString(words[0].Text) {
		return nil, 0, false
	}
	if !inquiryMonthRegex.MatchString(words[1].Text) || !yearRegex.MatchString(words[2].Text) {
		return nil, 0, false
	}
	parsed, err := time.Parse("02 Jan 2006", words[0].Text+" "+words[1].Text+" "+words[2].Text)
	if err != nil {
		return nil, 0, false
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted, 3, true
}

// readInquirySupplementary sorts a row into the description column or one of
// the right-aligned amount columns. Branch and reference number are printed
// between the dates and the description and have no place in the model, so a
// word that lands left of the description is dropped.
func readInquirySupplementary(
	transaction *Transaction,
	words []pdfdoc.Word,
	columns inquiryColumns,
) {
	for _, word := range words {
		switch {
		case nearEdge(word.X1, columns.debit):
			if value, ok := parseInquiryAmount(word.Text); ok {
				transaction.DebitAmount = value
			}
		case nearEdge(word.X1, columns.credit):
			if value, ok := parseInquiryAmount(word.Text); ok {
				transaction.CreditAmount = value
			}
		case nearEdge(word.X1, columns.balance):
			if value, ok := parseInquiryAmount(word.Text); ok {
				transaction.RunningBalance = value
			}
		case columns.description > 0 && word.X0 >= columns.description-8:
			if transaction.Description == "" {
				transaction.Description = word.Text
			} else {
				transaction.Description += " " + word.Text
			}
		}
	}
}

// nearEdge allows the point of slack between a header's right edge and the
// printed amount beneath it.
func nearEdge(x, edge float64) bool {
	return edge > 0 && math.Abs(x-edge) <= 2.5
}

// parseInquiryAmount reads the inquiry form's amounts, which use a comma as the
// thousand separator and a dot as the decimal separator ("1,008,423,400.22"),
// the opposite of the legacy form.
func parseInquiryAmount(text string) (float64, bool) {
	normalised := strings.ReplaceAll(text, ",", "")
	value, err := strconv.ParseFloat(strings.TrimSpace(normalised), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

// resolveYear takes the year from the statement period, falling back to the
// current year exactly as the legacy parser did (wrong for a January statement
// covering December, but it is the behaviour being replaced).
func resolveYear(info BankInfo, now time.Time) int {
	if info.Periode != nil {
		if match := yearRegex.FindStringSubmatch(*info.Periode); match != nil {
			if year, err := strconv.Atoi(match[1]); err == nil {
				return year
			}
		}
	}
	return now.Year()
}

func parseDate(text string, year int) *string {
	parsed, err := time.Parse("02/01/2006", text+"/"+strconv.Itoa(year))
	if err != nil {
		return nil
	}
	formatted := parsed.Format("2006-01-02T15:04:05")
	return &formatted
}

// parseAmount strips the Indonesian thousand separator: "1.500.000,50" is one
// and a half million, not one and a half.
func parseAmount(text string) (float64, bool) {
	normalised := strings.ReplaceAll(text, ".", "")
	normalised = strings.ReplaceAll(normalised, ",", ".")
	value, err := strconv.ParseFloat(strings.TrimSpace(normalised), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
