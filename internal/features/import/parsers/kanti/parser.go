package kanti

import (
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

var (
	periodeRegex  = regexp.MustCompile(`PERIODE\s*:\s*(.+)`)
	printDateRege = regexp.MustCompile(`TANGGAL CETAK\s*:\s*(.+)`)
)

// errNoText is what the legacy parser raised when the PDF had no text layer at
// all; the runner reports it as a failed scan rather than an empty statement.
var errNoText = errors.New("kanti: no text could be extracted from the PDF")

// dateLayouts are the formats seen in BPR Kanti statements. Order matters: the
// four-digit year is tried before the two-digit one. Python's strptime accepts
// a single-digit day for %d, so the unpadded layouts are needed as well: the
// printed dates are "5-02-2026", not "05-02-2026".
var dateLayouts = []string{
	"02-01-2006", "2-1-2006",
	"02-01-06", "2-1-06",
	"02/01/2006", "2/1/2006",
	"02/01/06", "2/1/06",
}

// Parser implements scanpipe.Direct and reads the plain text body.
type Parser struct{}

// System, Prompt and Decode exist only because scanpipe.Parser is the shape a
// source hands to the runner.
func (Parser) System() string { return "" }

func (Parser) Prompt(scanpipe.Text) string { return "" }

func (Parser) Decode(string) (any, error) {
	return nil, errors.New("kanti: statements are parsed from the text, not prompted")
}

// Result implements scanpipe.Direct.
func (Parser) Result(text scanpipe.Text, _ scanpipe.Input) (any, error) {
	lines := splitLines(text.Body)
	if len(lines) == 0 {
		return nil, errNoText
	}

	info := parseInfo(lines)
	transactions := parseTransactions(lines)

	sort.SliceStable(transactions, func(i, j int) bool {
		return transactionSortKey(transactions[i]).Before(transactionSortKey(transactions[j]))
	})

	credits := make([]float64, 0, len(transactions))
	debits := make([]float64, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.IsCredit {
			credits = append(credits, transaction.Amount)
		} else {
			debits = append(debits, transaction.Amount)
		}
	}

	// The opening balance is inferred by reversing the first row: the printed
	// running balance is already after that transaction.
	opening := 0.0
	if len(transactions) > 0 {
		first := transactions[0]
		opening = first.RunningBalance
		if first.IsCredit {
			opening -= first.Amount
		} else {
			opening += first.Amount
		}
	}
	closing := 0.0
	if len(transactions) > 0 {
		closing = transactions[len(transactions)-1].RunningBalance
	}

	pageCount := text.Pages
	statement := Statement{
		Info:              info,
		PDFMetadata:       &PDFMetadata{PageCount: &pageCount},
		Transactions:      transactions,
		TransactionCount:  len(transactions),
		OpeningBalance:    opening,
		ClosingBalance:    closing,
		TotalCreditAmount: stmt.SumCompensated(credits),
		TotalDebitAmount:  stmt.SumCompensated(debits),
		TotalCredit:       len(credits),
		TotalDebit:        len(debits),
	}
	return statement, nil
}

func splitLines(body string) []string {
	raw := strings.Split(body, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

// parseInfo walks the header lines. The order of the branches is the legacy
// order and it matters: a customer name is only taken from the first matching
// line, and address lines are everything else that does not start with "BPR".
func parseInfo(lines []string) BankInfo {
	info := BankInfo{}
	currency := "IDR"
	info.Currency = &currency

	addressLines := make([]string, 0, 8)
	nameFound := false

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "|") || strings.HasPrefix(line, "=") ||
			strings.HasPrefix(line, "-") {
			continue
		}

		switch {
		case strings.Contains(line, "NOMOR REKENING"):
			value := strings.TrimSpace(lastSegment(line, ":"))
			info.AccountNumber = &value
		case strings.HasPrefix(line, "KANTOR"):
			value := line
			info.Branch = &value
		case strings.Contains(line, "PLAFOND") && strings.Contains(line, ":"):
			value := strings.TrimSpace(lastSegment(line, ":"))
			if value != "" && value != ",00" && value != ".00" && value != "-" {
				if parsed, ok := parseAmount(value); ok {
					amount := parsed
					info.Plafond = &amount
				}
			}
		case strings.Contains(line, "PERIODE") && strings.Contains(line, ":"):
			if match := periodeRegex.FindStringSubmatch(line); match != nil {
				value := strings.TrimSpace(match[1])
				info.Periode = &value
			}
			if part := strings.TrimSpace(
				strings.Split(line, "PERIODE")[0],
			); part != "" &&
				!contains(addressLines, part) {
				addressLines = append(addressLines, part)
			}
		case strings.Contains(line, "TANGGAL CETAK") && strings.Contains(line, ":"):
			if match := printDateRege.FindStringSubmatch(line); match != nil {
				info.ReportDate = parseDate(strings.TrimSpace(match[1]))
			}
			if part := strings.TrimSpace(
				strings.Split(line, "TANGGAL CETAK")[0],
			); part != "" &&
				!contains(addressLines, part) {
				addressLines = append(addressLines, part)
			}
		case strings.Contains(line, "HALAMAN") && strings.Contains(line, ":"):
			// page footers carry no information
		case line == strings.ToUpper(line) && len(strings.Fields(line)) <= 6 &&
			!strings.ContainsAny(line, "|:=") && !nameFound && info.CustomerName == nil:
			value := line
			info.CustomerName = &value
			nameFound = true
		case !strings.HasPrefix(line, "BPR"):
			if !contains(addressLines, line) {
				addressLines = append(addressLines, line)
			}
		}
	}

	if len(addressLines) > 0 {
		address := strings.Join(addressLines, " ")
		info.CustomerAddress = &address
	}
	return info
}

func parseTransactions(lines []string) []Transaction {
	transactions := make([]Transaction, 0, 64)
	for _, line := range lines {
		transaction, ok := parseTableRow(line)
		if !ok {
			continue
		}
		transactions = append(transactions, transaction)
	}
	return transactions
}

// parseTableRow reads one "| a | b | c |" row. Seven columns are required;
// anything shorter is a wrapped description or a decorative line.
func parseTableRow(line string) (Transaction, bool) {
	if !strings.HasPrefix(strings.TrimSpace(line), "|") {
		return Transaction{}, false
	}
	trimmed := strings.Trim(strings.TrimSpace(line), "|")
	parts := strings.Split(trimmed, "|")
	if len(parts) < 7 {
		return Transaction{}, false
	}
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}

	posting := parts[0]
	valuta := parts[1]
	description := parts[2]
	code := parts[3]
	direction := parts[4]
	amountText := parts[5]
	balanceText := parts[6]

	if strings.Contains(posting, "Tanggal") && strings.Contains(posting, "Posting") {
		return Transaction{}, false
	}
	switch description {
	case "U r a i a n", "SALDO AWAL", "SALDO DIPINDAHKAN", "SALDO PINDAHAH", "SALDO AKHIR":
		return Transaction{}, false
	}
	if description == "" && amountText == "" && balanceText == "" {
		return Transaction{}, false
	}

	amount, hasAmount := parseAmount(amountText)
	balance, hasBalance := parseAmount(balanceText)
	if description == "" && !hasAmount && !hasBalance {
		return Transaction{}, false
	}

	return Transaction{
		PostingDate:     parseDate(posting),
		ValutaDate:      parseDate(valuta),
		Description:     description,
		TransactionCode: code,
		Amount:          amount,
		IsCredit:        direction == "K",
		RunningBalance:  balance,
	}, true
}

func transactionSortKey(transaction Transaction) time.Time {
	for _, value := range []*string{transaction.PostingDate, transaction.ValutaDate} {
		if value == nil {
			continue
		}
		if parsed, err := time.Parse("2006-01-02T15:04:05", *value); err == nil {
			return parsed
		}
	}
	// Sort order, not a date: rows without either date go last, matching
	// Python's datetime.min key.
	return time.Time{}
}

func parseDate(value string) *string {
	text := strings.TrimSpace(value)
	if text == "" {
		return nil
	}
	for _, layout := range dateLayouts {
		parsed, err := time.Parse(layout, text)
		if err != nil {
			continue
		}
		formatted := parsed.Format("2006-01-02T15:04:05")
		return &formatted
	}
	return nil
}

// parseAmount reads US-formatted amounts ("25,257,238.92") and treats the
// placeholders the statement prints for an empty cell as absent.
func parseAmount(value string) (float64, bool) {
	text := strings.TrimSpace(value)
	switch text {
	case "", ",00", ".00", "-":
		return 0, false
	}
	parsed, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func lastSegment(value, separator string) string {
	parts := strings.Split(value, separator)
	return parts[len(parts)-1]
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
