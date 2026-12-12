// Package setup creates the first administrator, the first budget, and the
// owner membership in one transaction. It answers 409 once any user exists.
package setup

const (
	currencyDefault = "IDR"
	timezoneDefault = "Asia/Jakarta"
	localeDefault   = "id"
	nameLengthMax   = 80
)
