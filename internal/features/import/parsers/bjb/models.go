// Package bjb reads Bank BJB "Account Activity" e-statements. The statement
// prints its amounts in exact columns, so the parser is deterministic and never
// asks the model.
package bjb

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "bjb"

// BankInfo is the account header. BJB lays the labels and values in one block
// on the left of page 1 and the customer address in a second column on the
// right, which is why the address is collected separately.
type BankInfo struct {
	Product         *string `json:"product"`
	AccountNumber   *string `json:"account_number"`
	AccountName     *string `json:"account_name"`
	Periode         *string `json:"periode"`
	Currency        *string `json:"currency"`
	Branch          *string `json:"branch"`
	ReportDate      *string `json:"report_date"`
	CustomerName    *string `json:"customer_name"`
	CustomerAddress *string `json:"customer_address"`
}

// Transaction is one statement line. BJB prints the posting date and the
// effective date as two named-month columns, and both are quoted with the year,
// so neither needs a clock.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	ValueDate       *string `json:"value_date"`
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
