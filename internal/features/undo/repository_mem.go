package undo

import (
	"context"
	"time"
)

type MemoryRepository struct{}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (r *MemoryRepository) Snapshot(context.Context, int64) (Snapshot, error) {
	return Snapshot{}, nil
}

func (r *MemoryRepository) State(context.Context, int64) (State, error) {
	return State{}, nil
}

func (r *MemoryRepository) Record(context.Context, RecordInput) (bool, error) {
	return false, nil
}

func (r *MemoryRepository) Undo(context.Context, int64, int64, time.Time) (State, error) {
	return State{}, ErrConflict
}

func (r *MemoryRepository) Redo(context.Context, int64, int64, time.Time) (State, error) {
	return State{}, ErrConflict
}

func (r *MemoryRepository) Checkout(
	context.Context,
	int64,
	int64,
	*string,
	time.Time,
) (State, error) {
	return State{}, ErrConflict
}
