// Package accounts owns the rekening a budget tracks and the reconciliation
// that proves a balance. Money is stored in minor units and sent as text.
package accounts

import (
	"regexp"
	"strings"

	"bajet/internal/platform/money"
)

const nameLengthMax = 80

var datePattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

var kinds = map[string]struct{}{
	"checking":       {},
	"savings":        {},
	"cash":           {},
	"e_wallet":       {},
	"credit_card":    {},
	"line_of_credit": {},
	"mortgage":       {},
	"auto_loan":      {},
	"student_loan":   {},
	"personal_loan":  {},
	"medical_debt":   {},
	"other_debt":     {},
	"asset":          {},
	"liability":      {},
	"loan":           {},
	"tracking":       {},
}

var budgetKinds = map[string]struct{}{
	"checking":       {},
	"savings":        {},
	"cash":           {},
	"e_wallet":       {},
	"credit_card":    {},
	"line_of_credit": {},
}

func validKind(kind string) bool {
	_, ok := kinds[kind]
	return ok
}

func defaultOnBudget(kind string) bool {
	_, ok := budgetKinds[kind]
	return ok
}

func parseAmount(raw string) (money.Amount, error) {
	if strings.TrimSpace(raw) == "" {
		return money.Zero, nil
	}
	return money.ParsePlain(raw)
}
