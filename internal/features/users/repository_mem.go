package users

import (
	"context"
	"strings"
	"time"
)

// MemoryRepository keeps accounts in a slice for tests and the CLI dry runs.
type MemoryRepository struct {
	users    []Credentials
	nextID   int64
	takenIDs map[string]struct{}
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{takenIDs: make(map[string]struct{})}
}

func (r *MemoryRepository) List(_ context.Context) ([]User, error) {
	result := make([]User, 0, len(r.users))
	for _, entry := range r.users {
		result = append(result, entry.User)
	}
	return result, nil
}

func (r *MemoryRepository) Count(_ context.Context) (int64, error) {
	return int64(len(r.users)), nil
}

func (r *MemoryRepository) FindByPublicID(_ context.Context, publicID string) (User, error) {
	for _, entry := range r.users {
		if entry.PublicID == publicID {
			return entry.User, nil
		}
	}
	return User{}, ErrNotFound
}

func (r *MemoryRepository) FindByUsername(_ context.Context, username string) (Credentials, error) {
	for _, entry := range r.users {
		if strings.EqualFold(entry.Username, username) {
			return entry, nil
		}
	}
	return Credentials{}, ErrNotFound
}

func (r *MemoryRepository) Create(_ context.Context, user User, passwordHash string) (User, error) {
	if _, ok := r.takenIDs[strings.ToLower(user.Username)]; ok {
		return User{}, ErrUsernameTaken
	}
	r.nextID++
	user.ID = r.nextID
	r.takenIDs[strings.ToLower(user.Username)] = struct{}{}
	r.users = append(r.users, Credentials{User: user, PasswordHash: passwordHash})
	return user, nil
}

func (r *MemoryRepository) UpdateProfile(
	_ context.Context,
	publicID, displayName, locale string,
	at time.Time,
) error {
	entry, err := r.find(publicID)
	if err != nil {
		return err
	}
	entry.DisplayName = displayName
	entry.Locale = locale
	entry.UpdatedAt = at
	return nil
}

func (r *MemoryRepository) UpdatePassword(
	_ context.Context,
	publicID, passwordHash string,
	_ time.Time,
) error {
	entry, err := r.find(publicID)
	if err != nil {
		return err
	}
	entry.PasswordHash = passwordHash
	return nil
}

func (r *MemoryRepository) SetActive(
	_ context.Context,
	publicID string,
	active bool,
	at time.Time,
) error {
	entry, err := r.find(publicID)
	if err != nil {
		return err
	}
	entry.IsActive = active
	entry.UpdatedAt = at
	return nil
}

func (r *MemoryRepository) SetAdmin(
	_ context.Context,
	publicID string,
	isAdmin bool,
	at time.Time,
) error {
	entry, err := r.find(publicID)
	if err != nil {
		return err
	}
	entry.IsAdmin = isAdmin
	entry.UpdatedAt = at
	return nil
}

func (r *MemoryRepository) find(publicID string) (*Credentials, error) {
	for index := range r.users {
		if r.users[index].PublicID == publicID {
			return &r.users[index], nil
		}
	}
	return nil, ErrNotFound
}
