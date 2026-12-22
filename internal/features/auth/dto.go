package auth

import "time"

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Platform string `json:"platform,omitempty"`
}

type RegisterRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// Session is the identity a caller carries after a successful login.
type Session struct {
	UserID      int64
	PublicID    string
	Username    string
	DisplayName string
	Locale      string
	IsAdmin     bool
}

type UserSummary struct {
	PublicID    string `json:"public_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Locale      string `json:"locale"`
	IsAdmin     bool   `json:"is_admin"`
}

type LoginResponse struct {
	User  UserSummary `json:"user"`
	Token string      `json:"token,omitempty"`
}

type OAuthProviderConfig struct {
	Provider        string
	Enabled         bool
	ClientID        string
	ClientSecret    string
	IssuerURL       string
	Scopes          string
	AppleTeamID     string
	AppleKeyID      string
	ApplePrivateKey string
}

type OAuthBegin struct {
	URL      string
	State    string
	Provider string
	Session  string
}

type CreateUserInput struct {
	PublicID     string
	Username     string
	DisplayName  string
	PasswordHash string
	Locale       string
	At           time.Time
}

type OAuthUserInput struct {
	PublicID    string
	Username    string
	DisplayName string
	Locale      string
	Provider    string
	Subject     string
	Email       string
	At          time.Time
}
