package categories

type Group struct {
	ID        int64
	PublicID  string
	BudgetID  int64
	Name      string
	SortOrder int
	IsHidden  bool
	IsLocked  bool
}

type Category struct {
	ID            int64
	PublicID      string
	BudgetID      int64
	GroupID       int64
	GroupPublicID string
	GroupName     string
	Name          string
	SortOrder     int
	IsHidden      bool
	IsDeleted     bool
}

type GroupResponse struct {
	PublicID  string `json:"public_id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
	IsHidden  bool   `json:"is_hidden"`
	IsLocked  bool   `json:"is_locked"`
}

type CategoryResponse struct {
	PublicID      string `json:"public_id"`
	GroupPublicID string `json:"group_public_id"`
	GroupName     string `json:"group_name"`
	Name          string `json:"name"`
	SortOrder     int    `json:"sort_order"`
	IsHidden      bool   `json:"is_hidden"`
}

type GroupRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order,omitempty"`
	IsHidden  bool   `json:"is_hidden,omitempty"`
}

type CategoryRequest struct {
	GroupPublicID string `json:"group_public_id"`
	Name          string `json:"name"`
	SortOrder     int    `json:"sort_order,omitempty"`
	IsHidden      bool   `json:"is_hidden,omitempty"`
}

type OrderRequest struct {
	IDs []string `json:"ids"`
}

type CategoryOrderItem struct {
	ID      string `json:"id"`
	GroupID string `json:"group_id"`
}

type CategoryOrderRequest struct {
	Items []CategoryOrderItem `json:"items"`
}

func (g Group) Response() GroupResponse {
	return GroupResponse{
		PublicID: g.PublicID, Name: g.Name, SortOrder: g.SortOrder, IsHidden: g.IsHidden,
		IsLocked: g.IsLocked,
	}
}

func (c Category) Response() CategoryResponse {
	return CategoryResponse{
		PublicID:      c.PublicID,
		GroupPublicID: c.GroupPublicID,
		GroupName:     c.GroupName,
		Name:          c.Name,
		SortOrder:     c.SortOrder,
		IsHidden:      c.IsHidden,
	}
}
