// Package danamon reads Danamon e-statements. The statement numbers are exact,
// so the parser is deterministic and never asks the model.
package danamon

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "danamon"

// BankInfo is the account header of one statement. The legacy service read it
// from labels scattered over page 1, so every field can be absent.
type BankInfo struct {
	Product       *string `json:"product"`
	AccountNumber *string `json:"account_number"`
	NasabahNumber *string `json:"nasabah_number"`
	Branch        *string `json:"branch"`
	Periode       *string `json:"periode"`
	Currency      *string `json:"currency"`
	CustomerName  *string `json:"customer_name"`
}

// Transaction is one statement line. Dates are the em dash style printed on the
// statement, kept as strings so a missing date stays null instead of year zero.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	ValueDate       *string `json:"value_date"`
	Description     string  `json:"description"`
	DebitAmount     float64 `json:"debit_amount"`
	CreditAmount    float64 `json:"credit_amount"`
	RunningBalance  float64 `json:"running_balance"`
}

// Statement is the payload the client reads. Danamon's legacy model carries no
// PDF metadata block, so neither does this one.
type Statement struct {
	Info              BankInfo      `json:"info"`
	TransactionCount  int           `json:"transaction_count"`
	OpeningBalance    float64       `json:"opening_balance"`
	ClosingBalance    float64       `json:"closing_balance"`
	TotalCreditAmount float64       `json:"total_credit_amount"`
	TotalDebitAmount  float64       `json:"total_debit_amount"`
	TotalCredit       int           `json:"total_credit"`
	TotalDebit        int           `json:"total_debit"`
	Transactions      []Transaction `json:"transactions"`
}
