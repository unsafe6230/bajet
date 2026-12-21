package users

import "time"

// User is one account as the application uses it.
type User struct {
	ID          int64
	PublicID    string
	Username    string
	DisplayName string
	Locale      string
	IsAdmin     bool
	IsActive    bool
	LastLoginAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Credentials is the authentication view of an account.
type Credentials struct {
	User
	PasswordHash string
}

// CreateInput is shared by the CLI, setup, and the admin endpoint.
type CreateInput struct {
	Username    string
	DisplayName string
	Password    string
	Locale      string
	IsAdmin     bool
}

func (u User) Response() UserResponse {
	return UserResponse{
		PublicID:    u.PublicID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Locale:      u.Locale,
		IsAdmin:     u.IsAdmin,
		IsActive:    u.IsActive,
		CreatedAt:   u.CreatedAt.UTC().Format(time.RFC3339),
	}
}

type UserResponse struct {
	PublicID    string `json:"public_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Locale      string `json:"locale"`
	IsAdmin     bool   `json:"is_admin"`
	IsActive    bool   `json:"is_active"`
	CreatedAt   string `json:"created_at"`
}

type CreateRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
	Locale      string `json:"locale,omitempty"`
	IsAdmin     bool   `json:"is_admin,omitempty"`
}

type UpdateProfileRequest struct {
	DisplayName string `json:"display_name"`
	Locale      string `json:"locale,omitempty"`
}

type SetPasswordRequest struct {
	Password string `json:"password"`
}

type SetActiveRequest struct {
	IsActive bool `json:"is_active"`
}

type SetAdminRequest struct {
	IsAdmin bool `json:"is_admin"`
}
