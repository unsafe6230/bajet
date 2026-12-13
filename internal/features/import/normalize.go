// Package estatement reads bank e-statements and normalises them to integer
// money. The legacy parsers in parsers/<bank> compute in float64 because the
// corpus was frozen against them; this package is the single boundary where
// that float becomes money.Amount, and the only place in the feature where a
// float is allowed to exist.
package estatement

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/money"
)

// AmountLimit is the largest absolute value a statement row may carry. A bank
// statement above ten trillion rupiah is not a household account, and the bound
// keeps the sum of a whole statement inside int64 minor units.
const AmountLimit = 1e13

var (
	// ErrAmountOutOfRange means a float is not a representable statement amount:
	// NaN, infinite, or at or above AmountLimit.
	ErrAmountOutOfRange = errors.New("estatement: amount out of range")
	// ErrDateMissing means a row carried no date at all.
	ErrDateMissing = errors.New("estatement: transaction date is missing")
	// ErrDateUnparsable means a date string is not one of the known layouts.
	ErrDateUnparsable = errors.New("estatement: transaction date is not recognised")
	// ErrBalanceMismatch means opening + credits - debits does not equal closing.
	ErrBalanceMismatch = errors.New("estatement: statement balance does not add up")
)

// Statement is one normalised bank statement.
type Statement struct {
	Bank          string     `json:"bank"`
	AccountNumber string     `json:"account_number"`
	Currency      string     `json:"currency"`
	PeriodStart   *time.Time `json:"period_start,omitempty"`
	PeriodEnd     *time.Time `json:"period_end,omitempty"`
	OpeningMinor  *int64     `json:"opening_minor,omitempty"`
	ClosingMinor  *int64     `json:"closing_minor,omitempty"`
	Rows          []Row      `json:"rows"`
}

// Row is one posted transaction, in minor units.
type Row struct {
	PostedAt          time.Time `json:"posted_at"`
	Description       string    `json:"description"`
	PayeeRaw          string    `json:"payee_raw"`
	AmountMinor       int64     `json:"amount_minor"`
	BalanceAfterMinor *int64    `json:"balance_after_minor,omitempty"`
}

// BalanceMismatchError carries the numbers so a review screen can show the
// difference instead of a boolean.
type BalanceMismatchError struct {
	Bank     string
	Opening  int64
	Credits  int64
	Debits   int64
	Computed int64
	Closing  int64
}

func (e *BalanceMismatchError) Error() string {
	return fmt.Sprintf(
		"estatement: %s balance mismatch: opening %d + credits %d - debits %d = %d, closing %d (off by %d)",
		e.Bank,
		e.Opening,
		e.Credits,
		e.Debits,
		e.Computed,
		e.Closing,
		e.Computed-e.Closing,
	)
}

func (e *BalanceMismatchError) Is(target error) bool { return target == ErrBalanceMismatch }

// Validate asserts opening + Σcredit − Σdebit == closing with zero tolerance.
// A statement missing either balance is accepted: the parsers that compose the
// closing from the last row still have to import.
func (s Statement) Validate() error {
	if s.OpeningMinor == nil || s.ClosingMinor == nil {
		return nil
	}
	opening := money.FromMinor(*s.OpeningMinor)
	var credits, debits money.Amount
	for _, row := range s.Rows {
		amount := money.FromMinor(row.AmountMinor)
		if amount.IsNegative() {
			next, err := debits.Sub(amount)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrAmountOutOfRange, err)
			}
			debits = next
			continue
		}
		next, err := credits.Add(amount)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrAmountOutOfRange, err)
		}
		credits = next
	}
	computed, err := opening.Add(credits)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAmountOutOfRange, err)
	}
	computed, err = computed.Sub(debits)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAmountOutOfRange, err)
	}
	if computed.Minor() != *s.ClosingMinor {
		return &BalanceMismatchError{
			Bank:     s.Bank,
			Opening:  *s.OpeningMinor,
			Credits:  credits.Minor(),
			Debits:   debits.Minor(),
			Computed: computed.Minor(),
			Closing:  *s.ClosingMinor,
		}
	}
	return nil
}

// PayeeTextLimit caps the derived payee so a review row stays one line.
const PayeeTextLimit = 60

var payeeNoise = map[string]bool{
	"TRSF":  true,
	"DB":    true,
	"FTSCY": true,
}

// DerivePayee shortens a bank description into a review payee. Banks print the
// card or account number and the nominal inside the description; those are not
// part of who was paid, so they are dropped. Letter case is left exactly as the
// bank printed it: a title-cased payee would be a different string to match.
func DerivePayee(description string) string {
	tokens := strings.Fields(strings.TrimSpace(description))
	kept := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if cleaned := cleanPayeeToken(token); cleaned != "" {
			kept = append(kept, cleaned)
		}
	}
	if len(kept) == 0 {
		if len(tokens) == 1 && isPayeeCode(tokens[0]) {
			return truncatePayee(tokens[0])
		}
		return ""
	}
	return truncatePayee(strings.Join(kept, " "))
}

func cleanPayeeToken(token string) string {
	if strings.Contains(token, "/") {
		parts := strings.Split(token, "/")
		kept := make([]string, 0, len(parts))
		for _, part := range parts {
			if cleaned := cleanPayeeToken(part); cleaned != "" {
				kept = append(kept, cleaned)
			}
		}
		return strings.Join(kept, "/")
	}
	if isPayeeNumber(token) || isPayeeCode(token) {
		return ""
	}
	return strings.Trim(stripLongDigits(token), ".,-/")
}

func isPayeeNumber(token string) bool {
	digits := 0
	separator := false
	for _, char := range token {
		switch {
		case char >= '0' && char <= '9':
			digits++
		case char == '.' || char == ',':
			separator = true
		default:
			return false
		}
	}
	return digits > 0 && (separator || digits >= 4)
}

func isPayeeCode(token string) bool {
	if payeeNoise[token] {
		return true
	}
	if !strings.HasPrefix(token, "WS") || len(token) <= 2 {
		return false
	}
	for _, char := range token[2:] {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func stripLongDigits(token string) string {
	kept := make([]rune, 0, len(token))
	run := make([]rune, 0, 8)
	flush := func() {
		if len(run) < 4 {
			kept = append(kept, run...)
		}
		run = run[:0]
	}
	for _, char := range token {
		if char >= '0' && char <= '9' {
			run = append(run, char)
			continue
		}
		flush()
		kept = append(kept, char)
	}
	flush()
	return string(kept)
}

func truncatePayee(text string) string {
	runes := []rune(text)
	if len(runes) <= PayeeTextLimit {
		return text
	}
	cut := string(runes[:PayeeTextLimit])
	if index := strings.LastIndex(cut, " "); index > 0 {
		cut = cut[:index]
	}
	return strings.TrimSpace(cut)
}

// MinorFromFloat converts a legacy parser float to minor units through decimal
// text. int64(v*100) is not used: 0.1+0.2 is 0.30000000000000004, and the
// truncation that follows loses a cent.
func MinorFromFloat(value float64) (int64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) >= AmountLimit {
		return 0, fmt.Errorf("%w: %v", ErrAmountOutOfRange, value)
	}
	text := strconv.FormatFloat(value, 'f', 2, 64)
	amount, err := money.Parse(text)
	if err != nil {
		return 0, fmt.Errorf("%w: %v: %v", ErrAmountOutOfRange, value, err)
	}
	return amount.Minor(), nil
}

// MinorFromFloatPtr keeps "absent" distinct from zero.
func MinorFromFloatPtr(value float64) (*int64, error) {
	minor, err := MinorFromFloat(value)
	if err != nil {
		return nil, err
	}
	return &minor, nil
}

// SignedMinor is the signed amount of a credit-flagged row.
func SignedMinor(amount float64, isCredit bool) (int64, error) {
	minor, err := MinorFromFloat(math.Abs(amount))
	if err != nil {
		return 0, err
	}
	if isCredit {
		return minor, nil
	}
	return -minor, nil
}

// NetMinor is credit minus debit for statements that print two columns.
func NetMinor(debit, credit float64) (int64, error) {
	credits, err := MinorFromFloat(math.Abs(credit))
	if err != nil {
		return 0, err
	}
	debits, err := MinorFromFloat(math.Abs(debit))
	if err != nil {
		return 0, err
	}
	return credits - debits, nil
}

var dateLayouts = []string{
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	time.RFC3339,
	"2006-01-02",
	"02/01/2006",
	"02-01-2006",
	"2 Jan 2006",
	"02 Jan 2006",
	"2 January 2006",
	"02 January 2006",
}

// PostedAt parses the normalized date the bank parsers emit. An empty value is
// a classified failure, never today: import must not invent a date.
func PostedAt(value *string) (time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return time.Time{}, ErrDateMissing
	}
	text := strings.TrimSpace(*value)
	for _, layout := range dateLayouts {
		parsed, err := time.Parse(layout, text)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: %q", ErrDateUnparsable, text)
}

// ParsePeriod reads the period label into a half-open pair of dates. It returns
// nil when the label is missing or in a shape this parser does not know; a
// period is cosmetic, and a statement is not rejected for it.
func ParsePeriod(label *string) (*time.Time, *time.Time) {
	if label == nil {
		return nil, nil
	}
	return parsePeriodText(strings.TrimSpace(*label))
}

// NewStatement fills the identity fields every adapter repeats. A period that
// the label does not spell out stays nil rather than guessing.
func NewStatement(bank string, accountNumber, currency, periode *string) Statement {
	start, end := ParsePeriod(periode)
	return Statement{
		Bank:          bank,
		AccountNumber: Text(accountNumber),
		Currency:      Text(currency),
		PeriodStart:   start,
		PeriodEnd:     end,
	}
}

// SetBalances records the opening and closing balances the statement prints.
func (s *Statement) SetBalances(opening, closing float64) error {
	value, err := MinorFromFloatPtr(opening)
	if err != nil {
		return err
	}
	s.OpeningMinor = value
	value, err = MinorFromFloatPtr(closing)
	if err != nil {
		return err
	}
	s.ClosingMinor = value
	return nil
}

// NewRow converts one parsed transaction. A zero amount is not a movement; the
// adapters drop it before calling here.
func NewRow(
	posted time.Time,
	payee, description string,
	amountMinor int64,
	balance float64,
) (Row, error) {
	after, err := MinorFromFloatPtr(balance)
	if err != nil {
		return Row{}, err
	}
	return Row{
		PostedAt:          posted,
		Description:       description,
		PayeeRaw:          payee,
		AmountMinor:       amountMinor,
		BalanceAfterMinor: after,
	}, nil
}

// Text dereferences an optional header field.
func Text(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

// MarshalJSON renders money as a decimal string, matching every other JSON
// surface in this repository. A JSON number would pass through a float in every
// browser and lose the exactness the integer was kept for.
func (s Statement) MarshalJSON() ([]byte, error) {
	type wireRow struct {
		PostedAt          string  `json:"posted_at"`
		Description       string  `json:"description"`
		PayeeRaw          string  `json:"payee_raw"`
		AmountMinor       string  `json:"amount_minor"`
		BalanceAfterMinor *string `json:"balance_after_minor,omitempty"`
	}
	type wireStatement struct {
		Bank          string     `json:"bank"`
		AccountNumber string     `json:"account_number"`
		Currency      string     `json:"currency"`
		PeriodStart   *time.Time `json:"period_start,omitempty"`
		PeriodEnd     *time.Time `json:"period_end,omitempty"`
		OpeningMinor  *string    `json:"opening_minor,omitempty"`
		ClosingMinor  *string    `json:"closing_minor,omitempty"`
		RowCount      int        `json:"row_count"`
		Rows          []wireRow  `json:"rows"`
	}
	out := wireStatement{
		Bank:          s.Bank,
		AccountNumber: s.AccountNumber,
		Currency:      s.Currency,
		PeriodStart:   s.PeriodStart,
		PeriodEnd:     s.PeriodEnd,
		OpeningMinor:  moneyString(s.OpeningMinor),
		ClosingMinor:  moneyString(s.ClosingMinor),
		RowCount:      len(s.Rows),
		Rows:          make([]wireRow, 0, len(s.Rows)),
	}
	for _, row := range s.Rows {
		out.Rows = append(out.Rows, wireRow{
			PostedAt:          row.PostedAt.Format(time.RFC3339),
			Description:       row.Description,
			PayeeRaw:          row.PayeeRaw,
			AmountMinor:       money.FromMinor(row.AmountMinor).String(),
			BalanceAfterMinor: moneyString(row.BalanceAfterMinor),
		})
	}
	return json.Marshal(out)
}

func moneyString(minor *int64) *string {
	if minor == nil {
		return nil
	}
	text := money.FromMinor(*minor).String()
	return &text
}
