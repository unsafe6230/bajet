// Package bpddiy reads BPD DIY e-statements. The description spans several
// visual rows around the row that carries the date and the amounts, so the
// parser groups words into rows first and then walks them.
package bpddiy

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "bpddiy"

// BankInfo is the account header, read from the top of page 1.
type BankInfo struct {
	AccountNumber *string `json:"account_number"`
	CustomerName  *string `json:"customer_name"`
	Periode       *string `json:"periode"`
	Currency      *string `json:"currency"`
	Branch        *string `json:"branch"`
	ReportDate    *string `json:"report_date"`
}

// Transaction is one statement line. BPD DIY prints one signed amount with a
// credit flag derived from which column it appeared in.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	Description     string  `json:"description"`
	Amount          float64 `json:"amount"`
	IsCredit        bool    `json:"is_credit"`
	RunningBalance  float64 `json:"running_balance"`
}

// PDFMetadata is the document identity the client uses for integrity checks.
// Unlike the other banks, this template carries no security or font block.
type PDFMetadata struct {
	FileSizeBytes    *int64  `json:"file_size_bytes"`
	FileHashSHA1     *string `json:"file_hash_sha1"`
	PDFVersion       *string `json:"pdf_version"`
	PageCount        *int    `json:"page_count"`
	Title            *string `json:"title"`
	Author           *string `json:"author"`
	Producer         *string `json:"producer"`
	Creator          *string `json:"creator"`
	CreationDate     *string `json:"creation_date"`
	ModificationDate *string `json:"modification_date"`
}

// Statement is the result stored and returned to the client.
type Statement struct {
	Info              BankInfo      `json:"info"`
	PDFMetadata       *PDFMetadata  `json:"pdf_metadata"`
	TransactionCount  int           `json:"transaction_count"`
	OpeningBalance    float64       `json:"opening_balance"`
	ClosingBalance    float64       `json:"closing_balance"`
	TotalCreditAmount float64       `json:"total_credit_amount"`
	TotalDebitAmount  float64       `json:"total_debit_amount"`
	TotalCredit       int           `json:"total_credit"`
	TotalDebit        int           `json:"total_debit"`
	Transactions      []Transaction `json:"transactions"`
}
