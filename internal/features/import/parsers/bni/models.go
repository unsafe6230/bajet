// Package bni reads BNI e-statements. BNI has three templates — retail,
// corporate "Account Statement", and the A3 "Transaction Inquiry" report — and
// they do not share a layout, so the parser detects the template first.
package bni

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "bni"

// BankInfo is the account header. BNI's legacy model carries no PDF metadata
// block.
type BankInfo struct {
	Product         *string `json:"product"`
	AccountNumber   *string `json:"account_number"`
	Periode         *string `json:"periode"`
	Currency        *string `json:"currency"`
	Branch          *string `json:"branch"`
	CustomerAddress *string `json:"customer_address"`
	CustomerName    *string `json:"customer_name"`
}

// Transaction is one statement line. BNI prints one signed amount per row with
// a separate credit flag, rather than debit and credit columns.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	Description     string  `json:"description"`
	Amount          float64 `json:"amount"`
	IsCredit        bool    `json:"is_credit"`
	RunningBalance  float64 `json:"running_balance"`
}

// Statement is the result stored and returned to the client.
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
