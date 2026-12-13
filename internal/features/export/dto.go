package export

// Budget is the header object every export carries.
type Budget struct {
	PublicID   string `json:"public_id"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	FirstMonth string `json:"first_month"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type Account struct {
	PublicID              string  `json:"public_id"`
	Name                  string  `json:"name"`
	Kind                  string  `json:"kind"`
	OpeningBalance        string  `json:"opening_balance"`
	IsOnBudget            bool    `json:"is_on_budget"`
	IsClosed              bool    `json:"is_closed"`
	SortOrder             int64   `json:"sort_order"`
	PaymentCategoryPublic *string `json:"payment_category_public_id"`
	CreatedAt             string  `json:"created_at"`
	UpdatedAt             string  `json:"updated_at"`
}

type Category struct {
	PublicID      string `json:"public_id"`
	GroupPublicID string `json:"group_public_id"`
	GroupName     string `json:"group_name"`
	Name          string `json:"name"`
	SortOrder     int64  `json:"sort_order"`
	IsHidden      bool   `json:"is_hidden"`
	IsDeleted     bool   `json:"is_deleted"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type Payee struct {
	PublicID             string  `json:"public_id"`
	Name                 string  `json:"name"`
	LastCategoryPublicID *string `json:"last_category_public_id"`
	Ignored              bool    `json:"ignored"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

type Transaction struct {
	PublicID         string  `json:"public_id"`
	AccountPublicID  string  `json:"account_public_id"`
	PayeePublicID    *string `json:"payee_public_id"`
	CategoryPublicID *string `json:"category_public_id"`
	OccurredOn       string  `json:"occurred_on"`
	Amount           string  `json:"amount"`
	Memo             string  `json:"memo"`
	State            string  `json:"state"`
	Source           string  `json:"source"`
	TransferGroupID  *string `json:"transfer_group_id"`
	ParentPublicID   *string `json:"parent_public_id"`
	ImportRowID      *int64  `json:"import_row_id"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeletedAt        *string `json:"deleted_at"`
}

type Split struct {
	TransactionPublicID string `json:"transaction_public_id"`
	CategoryPublicID    string `json:"category_public_id"`
	Amount              string `json:"amount"`
	Memo                string `json:"memo"`
	CreatedAt           string `json:"created_at"`
}

type Assignment struct {
	Month            string `json:"month"`
	CategoryPublicID string `json:"category_public_id"`
	Amount           string `json:"amount"`
	UpdatedAt        string `json:"updated_at"`
}

type Target struct {
	CategoryPublicID string  `json:"category_public_id"`
	Cadence          string  `json:"cadence"`
	Behavior         string  `json:"behavior"`
	Amount           string  `json:"amount"`
	DueDay           *int64  `json:"due_day"`
	DueMonth         *int64  `json:"due_month"`
	DueDate          *string `json:"due_date"`
	RepeatMonths     *int64  `json:"repeat_months"`
	StartMonth       *string `json:"start_month"`
	EndMonth         *string `json:"end_month"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type Import struct {
	PublicID        string  `json:"public_id"`
	AccountPublicID *string `json:"account_public_id"`
	Bank            *string `json:"bank"`
	AccountNumber   *string `json:"account_number"`
	Status          string  `json:"status"`
	ErrorCode       *string `json:"error_code"`
	ErrorDetail     *string `json:"error_detail"`
	PasswordUsed    bool    `json:"password_used"`
	PeriodStart     *string `json:"period_start"`
	PeriodEnd       *string `json:"period_end"`
	Opening         *string `json:"opening"`
	Closing         *string `json:"closing"`
	ComputedClosing *string `json:"computed_closing"`
	RowCount        int64   `json:"row_count"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type ImportRow struct {
	ImportPublicID            string  `json:"import_public_id"`
	LineNo                    int64   `json:"line_no"`
	PostedAt                  string  `json:"posted_at"`
	PayeeText                 string  `json:"payee_text"`
	Description               string  `json:"description"`
	Amount                    string  `json:"amount"`
	BalanceAfter              *string `json:"balance_after"`
	Status                    string  `json:"status"`
	TransactionPublicID       *string `json:"transaction_public_id"`
	CategoryPublicID          *string `json:"category_public_id"`
	SuggestedCategoryPublicID *string `json:"suggested_category_public_id"`
	DuplicateOfPublicID       *string `json:"duplicate_of_public_id"`
}
