package apitoken

import (
	"context"
	"time"
)

// MemoryRepository keeps device tokens in memory for tests and simulation.
type MemoryRepository struct {
	tokens []DeviceToken
	hashes map[string]int
	nextID int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{hashes: make(map[string]int)}
}

func (r *MemoryRepository) List(_ context.Context, userID int64) ([]DeviceToken, error) {
	var result []DeviceToken
	for _, token := range r.tokens {
		if token.UserID == userID {
			result = append(result, token)
		}
	}
	return result, nil
}

func (r *MemoryRepository) Create(
	_ context.Context,
	token DeviceToken,
	hash string,
) (DeviceToken, error) {
	r.nextID++
	r.hashes[hash] = len(r.tokens)
	r.tokens = append(r.tokens, token)
	return token, nil
}

func (r *MemoryRepository) Revoke(
	_ context.Context,
	userID int64,
	publicID string,
	at time.Time,
) error {
	for index := range r.tokens {
		if r.tokens[index].UserID == userID && r.tokens[index].PublicID == publicID {
			r.tokens[index].RevokedAt = &at
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) FindByHash(_ context.Context, hash string) (Found, error) {
	index, ok := r.hashes[hash]
	if !ok {
		return Found{}, ErrNotFound
	}
	token := r.tokens[index]
	return Found{
		ID:        int64(index),
		UserID:    token.UserID,
		PublicID:  token.PublicID,
		Scopes:    token.Scopes,
		RevokedAt: token.RevokedAt,
	}, nil
}

func (r *MemoryRepository) Touch(_ context.Context, id int64, at time.Time) error {
	if id < 0 || int(id) >= len(r.tokens) {
		return ErrNotFound
	}
	r.tokens[id].LastUsedAt = &at
	return nil
}
