// Package cimb reads CIMB Niaga e-statements. The numbers are exact, so the
// parser is deterministic and never asks the model.
package cimb

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "cimb"

// BankInfo is the account header, read from page 1 only.
type BankInfo struct {
	Product       *string `json:"product"`
	AccountNumber *string `json:"account_number"`
	Periode       *string `json:"periode"`
	Currency      *string `json:"currency"`
	CustomerName  *string `json:"customer_name"`
}

// Transaction is one statement line. CIMB prints no value date, and the
// description accumulates one line per printed row.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	Description     string  `json:"description"`
	DebitAmount     float64 `json:"debit_amount"`
	CreditAmount    float64 `json:"credit_amount"`
	RunningBalance  float64 `json:"running_balance"`
}

// Statement is the payload the client reads.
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
