package auth

import (
	"context"
	"strings"
	"time"
)

// MemoryRepository backs the service tests; it stores only what login reads.
type MemoryRepository struct {
	users []LoginUser
}

func NewMemoryRepository(users ...LoginUser) *MemoryRepository {
	return &MemoryRepository{users: users}
}

func (r *MemoryRepository) FindForLogin(_ context.Context, username string) (LoginUser, error) {
	for _, user := range r.users {
		if strings.EqualFold(user.Username, username) {
			return user, nil
		}
	}
	return LoginUser{}, ErrInvalidCredentials
}

func (r *MemoryRepository) TouchLastLogin(_ context.Context, id int64, _ time.Time) error {
	for index := range r.users {
		if r.users[index].ID == id {
			return nil
		}
	}
	return ErrInvalidCredentials
}
