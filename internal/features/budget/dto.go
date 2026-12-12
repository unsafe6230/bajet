package budget

// Budget is one budget plus the caller's role in it.
type Budget struct {
	ID         int64
	PublicID   string
	Name       string
	Currency   string
	Timezone   string
	FirstMonth string
	Role       string
}

// Membership is what a budget-scoped middleware needs to resolve.
type Membership struct {
	ID       int64
	PublicID string
	Role     string
}

// Member is one row of the member list.
type Member struct {
	UserPublicID string
	Username     string
	DisplayName  string
	Role         string
}

type BudgetResponse struct {
	PublicID   string `json:"public_id"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	FirstMonth string `json:"first_month"`
	Role       string `json:"role"`
}

type CreateRequest struct {
	Name       string `json:"name"`
	Currency   string `json:"currency,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	FirstMonth string `json:"first_month"`
}

type UpdateRequest struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone,omitempty"`
}

type AddMemberRequest struct {
	UserPublicID string `json:"user_public_id"`
	Role         string `json:"role,omitempty"`
}

type MemberResponse struct {
	UserPublicID string `json:"user_public_id"`
	Username     string `json:"username"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"`
}

func (b Budget) Response() BudgetResponse {
	return BudgetResponse{
		PublicID:   b.PublicID,
		Name:       b.Name,
		Currency:   b.Currency,
		Timezone:   b.Timezone,
		FirstMonth: b.FirstMonth,
		Role:       b.Role,
	}
}

func (m Member) Response() MemberResponse {
	return MemberResponse(m)
}
