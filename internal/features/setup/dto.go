package setup

type StatusResponse struct {
	Required bool `json:"required"`
}

type Request struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
	BudgetName  string `json:"budget_name"`
	FirstMonth  string `json:"first_month,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
	Currency    string `json:"currency,omitempty"`
}

// Initialized is what the caller needs to sign the new administrator in.
type Initialized struct {
	UserID       int64
	UserPublicID string
	Username     string
	DisplayName  string
	Locale       string
	BudgetID     int64
	BudgetPublic string
	BudgetName   string
	Currency     string
	Timezone     string
	FirstMonth   string
}

type Response struct {
	User   UserResponse   `json:"user"`
	Budget BudgetResponse `json:"budget"`
}

type UserResponse struct {
	PublicID    string `json:"public_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Locale      string `json:"locale"`
	IsAdmin     bool   `json:"is_admin"`
}

type BudgetResponse struct {
	PublicID   string `json:"public_id"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	FirstMonth string `json:"first_month"`
	Role       string `json:"role"`
}

func (i Initialized) Response() Response {
	return Response{
		User: UserResponse{
			PublicID:    i.UserPublicID,
			Username:    i.Username,
			DisplayName: i.DisplayName,
			Locale:      i.Locale,
			IsAdmin:     true,
		},
		Budget: BudgetResponse{
			PublicID:   i.BudgetPublic,
			Name:       i.BudgetName,
			Currency:   i.Currency,
			Timezone:   i.Timezone,
			FirstMonth: i.FirstMonth,
			Role:       "owner",
		},
	}
}
