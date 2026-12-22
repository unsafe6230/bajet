package auth

import (
	"context"
	"strings"
	"time"
)

type memoryIdentity struct {
	provider string
	subject  string
	userID   int64
}

// MemoryRepository backs the service tests; it stores only what login reads.
type MemoryRepository struct {
	users      []LoginUser
	identities []memoryIdentity
	nextID     int64
}

func NewMemoryRepository(users ...LoginUser) *MemoryRepository {
	nextID := int64(0)
	for _, user := range users {
		if user.ID > nextID {
			nextID = user.ID
		}
	}
	return &MemoryRepository{users: users, nextID: nextID}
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

func (r *MemoryRepository) UsernameTaken(_ context.Context, username string) (bool, error) {
	for _, user := range r.users {
		if strings.EqualFold(user.Username, username) {
			return true, nil
		}
	}
	return false, nil
}

func (r *MemoryRepository) CreateUser(
	_ context.Context,
	input CreateUserInput,
) (LoginUser, error) {
	taken, _ := r.UsernameTaken(context.Background(), input.Username)
	if taken {
		return LoginUser{}, ErrUsernameTaken
	}
	r.nextID++
	user := LoginUser{
		ID:           r.nextID,
		PublicID:     input.PublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		Locale:       input.Locale,
		PasswordHash: input.PasswordHash,
		IsActive:     true,
	}
	r.users = append(r.users, user)
	return user, nil
}

func (r *MemoryRepository) FindOAuthUser(
	_ context.Context,
	provider, subject string,
) (LoginUser, error) {
	for _, identity := range r.identities {
		if identity.provider == provider && identity.subject == subject {
			return r.userByID(identity.userID)
		}
	}
	return LoginUser{}, ErrOAuthIdentityNotFound
}

func (r *MemoryRepository) CreateOAuthUser(
	_ context.Context,
	input OAuthUserInput,
) (LoginUser, error) {
	taken, _ := r.UsernameTaken(context.Background(), input.Username)
	if taken {
		return LoginUser{}, ErrUsernameTaken
	}
	r.nextID++
	user := LoginUser{
		ID:          r.nextID,
		PublicID:    input.PublicID,
		Username:    input.Username,
		DisplayName: input.DisplayName,
		Locale:      input.Locale,
		IsActive:    true,
	}
	r.users = append(r.users, user)
	r.identities = append(r.identities, memoryIdentity{
		provider: input.Provider,
		subject:  input.Subject,
		userID:   user.ID,
	})
	return user, nil
}

func (r *MemoryRepository) userByID(id int64) (LoginUser, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return LoginUser{}, ErrOAuthIdentityNotFound
}
