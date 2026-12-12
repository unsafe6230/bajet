// Package budget owns budgets and who may see them. Membership is the only
// tenancy boundary: a caller who is not a member must not learn that a budget
// exists.
package budget

import "regexp"

const (
	roleOwner  = "owner"
	roleMember = "member"

	currencyDefault = "IDR"
	timezoneDefault = "Asia/Jakarta"
	nameLengthMax   = 80
)

var (
	monthPattern    = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	datePattern     = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
)

var roles = map[string]struct{}{
	roleOwner:  {},
	roleMember: {},
}
