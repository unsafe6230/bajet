package undo

import (
	"context"
	"time"
)

type Repository interface {
	Snapshot(ctx context.Context, budgetID int64) (Snapshot, error)
	State(ctx context.Context, budgetID int64) (State, error)
	Record(ctx context.Context, input RecordInput) (bool, error)
	Undo(ctx context.Context, budgetID, actorID int64, at time.Time) (State, error)
	Redo(ctx context.Context, budgetID, actorID int64, at time.Time) (State, error)
	Checkout(
		ctx context.Context,
		budgetID, actorID int64,
		targetID *string,
		at time.Time,
	) (State, error)
}
