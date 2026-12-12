package passkeys

import (
	"bytes"
	"context"
	"time"
)

// MemoryRepository keeps credentials in memory for tests.
type MemoryRepository struct {
	users       []User
	credentials map[string][]Stored
	login       map[string]string
}

func NewMemoryRepository(users ...User) *MemoryRepository {
	return &MemoryRepository{
		users:       users,
		credentials: make(map[string][]Stored),
		login:       make(map[string]string),
	}
}

func (r *MemoryRepository) FindUser(_ context.Context, publicID string) (User, error) {
	for _, user := range r.users {
		if user.PublicID == publicID {
			return user, nil
		}
	}
	return User{}, ErrUserAbsent
}

func (r *MemoryRepository) List(_ context.Context, publicID string) ([]Stored, error) {
	if _, err := r.FindUser(context.Background(), publicID); err != nil {
		return nil, err
	}
	return append([]Stored(nil), r.credentials[publicID]...), nil
}

func (r *MemoryRepository) Save(_ context.Context, publicID string, credential Stored) error {
	for _, existing := range r.credentials[publicID] {
		if bytes.Equal(existing.CredentialID, credential.CredentialID) {
			return ErrConflict
		}
	}
	r.credentials[publicID] = append(r.credentials[publicID], credential)
	r.login[string(credential.CredentialID)] = publicID
	return nil
}

func (r *MemoryRepository) Touch(
	_ context.Context,
	publicID string,
	credentialID []byte,
	at time.Time,
) error {
	for index := range r.credentials[publicID] {
		if bytes.Equal(r.credentials[publicID][index].CredentialID, credentialID) {
			r.credentials[publicID][index].LastUsedAt = &at
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) Delete(
	_ context.Context,
	publicID string,
	credentialID []byte,
) error {
	entries := r.credentials[publicID]
	for index := range entries {
		if bytes.Equal(entries[index].CredentialID, credentialID) {
			r.credentials[publicID] = append(entries[:index], entries[index+1:]...)
			delete(r.login, string(credentialID))
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) FindLoginUser(
	_ context.Context,
	credentialID []byte,
) (User, error) {
	publicID, ok := r.login[string(credentialID)]
	if !ok {
		return User{}, ErrUserAbsent
	}
	return r.FindUser(context.Background(), publicID)
}
