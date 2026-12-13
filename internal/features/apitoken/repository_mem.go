package apitoken

import (
	"context"
	"sync"
	"time"
)

// MemoryRepository keeps device tokens and pairings in memory for tests.
type MemoryRepository struct {
	mu       sync.Mutex
	tokens   []DeviceToken
	hashes   map[string]int
	pairings []Pairing
	codes    map[string]int
	nextID   int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		hashes: make(map[string]int),
		codes:  make(map[string]int),
	}
}

func (r *MemoryRepository) List(_ context.Context, userID int64) ([]DeviceToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []DeviceToken
	for _, token := range r.tokens {
		if token.UserID == userID {
			result = append(result, token)
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(
	_ context.Context,
	userID int64,
	publicID string,
) (DeviceToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, token := range r.tokens {
		if token.UserID == userID && token.PublicID == publicID {
			return token, nil
		}
	}
	return DeviceToken{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	token DeviceToken,
	hash string,
) (DeviceToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	token.ID = r.nextID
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
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.tokens {
		if r.tokens[index].UserID == userID && r.tokens[index].PublicID == publicID {
			if r.tokens[index].RevokedAt != nil {
				return ErrNotFound
			}
			r.tokens[index].RevokedAt = &at
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) FindByHash(_ context.Context, hash string) (Found, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	index, ok := r.hashes[hash]
	if !ok {
		return Found{}, ErrNotFound
	}
	token := r.tokens[index]
	return Found{
		ID:             token.ID,
		UserID:         token.UserID,
		PublicID:       token.PublicID,
		DevicePublicID: token.PublicID,
		Scopes:         token.Scopes,
		LastUsedAt:     token.LastUsedAt,
		RevokedAt:      token.RevokedAt,
	}, nil
}

func (r *MemoryRepository) Touch(
	_ context.Context,
	id int64,
	at time.Time,
	ip string,
	threshold time.Time,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.tokens {
		if r.tokens[index].ID != id {
			continue
		}
		if r.tokens[index].LastUsedAt != nil && !r.tokens[index].LastUsedAt.Before(threshold) {
			return nil
		}
		r.tokens[index].LastUsedAt = &at
		r.tokens[index].LastIP = ip
		return nil
	}
	return ErrNotFound
}

func (r *MemoryRepository) CreatePairing(
	_ context.Context,
	pairing Pairing,
	codeHash string,
) (Pairing, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	pairing.ID = r.nextID
	r.codes[codeHash] = len(r.pairings)
	r.pairings = append(r.pairings, pairing)
	return pairing, nil
}

func (r *MemoryRepository) ListPairings(
	_ context.Context,
	userID int64,
	at time.Time,
) ([]Pairing, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []Pairing
	for _, pairing := range r.pairings {
		if pairing.UserID == userID && pairing.ConsumedAt == nil && pairing.ExpiresAt.After(at) {
			result = append(result, pairing)
		}
	}
	return result, nil
}

func (r *MemoryRepository) FindPairingByHash(_ context.Context, hash string) (Pairing, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	index, ok := r.codes[hash]
	if !ok {
		return Pairing{}, ErrNotFound
	}
	return r.pairings[index], nil
}

func (r *MemoryRepository) MarkPairingConsumed(
	_ context.Context,
	id int64,
	at time.Time,
) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.pairings {
		if r.pairings[index].ID == id && r.pairings[index].ConsumedAt == nil {
			r.pairings[index].ConsumedAt = &at
			return true, nil
		}
	}
	return false, nil
}

func (r *MemoryRepository) BumpPairingAttempts(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.pairings {
		if r.pairings[index].ID == id {
			r.pairings[index].Attempts++
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) DeletePairing(_ context.Context, userID int64, publicID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.pairings {
		if r.pairings[index].UserID == userID && r.pairings[index].PublicID == publicID {
			r.pairings = append(r.pairings[:index], r.pairings[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) DeleteActivePairings(
	_ context.Context,
	userID int64,
	platform string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.pairings[:0]
	for _, pairing := range r.pairings {
		if pairing.UserID == userID && pairing.Platform == platform && pairing.ConsumedAt == nil {
			continue
		}
		kept = append(kept, pairing)
	}
	r.pairings = kept
	return nil
}

func (r *MemoryRepository) PairingIdentity(
	_ context.Context,
	_ int64,
	_ int64,
) (Identity, error) {
	return Identity{
		UserPublicID: "usr_memory", Username: "memory", DisplayName: "Memory",
		BudgetPublicID: "bud_memory", BudgetName: "Rumah",
	}, nil
}
