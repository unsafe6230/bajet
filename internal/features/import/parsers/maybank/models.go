// Package maybank reads Maybank Indonesia "Consolidated Statement" PDFs.
//
// The statement opens with two summary pages, prints one transaction table for
// the savings account, and closes with an information page. A transaction line
// is not self-contained: the description wraps around the dated amount row, so
// a reference line can sit above it and the counterparty below it. The parser
// therefore reads the whole table per page and attaches every description row
// to the dated row it is printed closest to.
package maybank

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "maybank"

// BankInfo is the account header. Maybank prints the holder on page 1 and the
// product and account number on the first page of the transaction table.
type BankInfo struct {
	Product       *string `json:"product"`
	AccountNumber *string `json:"account_number"`
	CustomerName  *string `json:"customer_name"`
	CIF           *string `json:"cif"`
	Periode       *string `json:"periode"`
	Currency      *string `json:"currency"`
}

// Transaction is one statement line. Maybank prints debits as negative numbers
// in their own column; the sign is dropped here so debit_amount is always the
// magnitude, matching every other statement slice.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	Description     string  `json:"description"`
	DebitAmount     float64 `json:"debit_amount"`
	CreditAmount    float64 `json:"credit_amount"`
	RunningBalance  float64 `json:"running_balance"`
}

// Statement is the payload the client reads. The field order matches the other
// statement slices so a client can diff two banks without a mapping table.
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
