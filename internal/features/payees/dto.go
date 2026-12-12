package payees

type Payee struct {
	ID                 int64
	PublicID           string
	BudgetID           int64
	Name               string
	LastCategoryID     int64
	LastCategoryPublic *string
	Ignored            bool
}

type Response struct {
	PublicID       string  `json:"public_id"`
	Name           string  `json:"name"`
	LastCategoryID *string `json:"last_category_public_id"`
	Ignored        bool    `json:"ignored"`
}

type Request struct {
	Name           string `json:"name"`
	LastCategoryID string `json:"last_category_public_id,omitempty"`
	Ignored        bool   `json:"ignored,omitempty"`
}

func (p Payee) Response() Response {
	return Response{
		PublicID:       p.PublicID,
		Name:           p.Name,
		LastCategoryID: p.LastCategoryPublic,
		Ignored:        p.Ignored,
	}
}
