package undo

type NodeResponse struct {
	ID          string         `json:"id"`
	ParentID    *string        `json:"parent_id"`
	Action      string         `json:"action"`
	LabelKey    string         `json:"label_key"`
	LabelParams map[string]any `json:"label_params"`
	Target      string         `json:"target"`
	CreatedAt   string         `json:"created_at"`
	Depth       int            `json:"depth"`
	Active      bool           `json:"active"`
	OnHeadPath  bool           `json:"on_head_path"`
}

type TreeResponse struct {
	HeadID *string        `json:"head_id"`
	RedoID *string        `json:"redo_id"`
	Nodes  []NodeResponse `json:"nodes"`
}

type CheckoutRequest struct {
	NodeID *string `json:"node_id"`
}

type ConflictResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
