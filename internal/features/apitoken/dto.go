package apitoken

import "time"

// DeviceToken is the persisted metadata; the secret itself is never returned
// again after creation.
type DeviceToken struct {
	PublicID   string
	UserID     int64
	Name       string
	Platform   string
	Scopes     []string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

// Created carries the one-time plaintext token next to its metadata.
type Created struct {
	Token  string      `json:"token"`
	Device DeviceToken `json:"device"`
}

type CreateRequest struct {
	Name     string   `json:"name"`
	Platform string   `json:"platform"`
	Scopes   []string `json:"scopes,omitempty"`
}

type DeviceResponse struct {
	PublicID   string   `json:"public_id"`
	Name       string   `json:"name"`
	Platform   string   `json:"platform"`
	Scopes     []string `json:"scopes"`
	CreatedAt  string   `json:"created_at"`
	LastUsedAt *string  `json:"last_used_at"`
	RevokedAt  *string  `json:"revoked_at"`
}

type CreatedResponse struct {
	Token  string         `json:"token"`
	Device DeviceResponse `json:"device"`
}

func toResponse(token DeviceToken) DeviceResponse {
	return DeviceResponse{
		PublicID:   token.PublicID,
		Name:       token.Name,
		Platform:   token.Platform,
		Scopes:     token.Scopes,
		CreatedAt:  token.CreatedAt.UTC().Format(time.RFC3339),
		LastUsedAt: formatOptional(token.LastUsedAt),
		RevokedAt:  formatOptional(token.RevokedAt),
	}
}

func formatOptional(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
}
