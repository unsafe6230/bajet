package undo

import (
	"errors"
	"fmt"
	"time"
)

const (
	maxNodes      = 500
	schemaVersion = 1
)

var (
	ErrConflict = errors.New("undo conflict")
	ErrNotFound = errors.New("undo target not found")
)

type Node struct {
	ID            int64
	PublicID      string
	BudgetID      int64
	ParentID      *int64
	ActorUserID   *int64
	Action        string
	LabelKey      string
	LabelParams   string
	Target        string
	InversePatch  string
	ForwardPatch  string
	SchemaVersion int64
	Depth         int64
	CreatedAt     time.Time
}

type Head struct {
	BudgetID    int64
	HeadNodeID  *int64
	RedoChildID *int64
	UpdatedAt   string
	UpdatedBy   *int64
}

type State struct {
	Head  Head
	Nodes []Node
}

type RecordInput struct {
	BudgetID     int64
	ActorUserID  int64
	Action       string
	LabelKey     string
	LabelParams  string
	Target       string
	InversePatch string
	ForwardPatch string
	CreatedAt    time.Time
}

func (n Node) String() string {
	return fmt.Sprintf("%s (%s)", n.LabelKey, n.PublicID)
}
