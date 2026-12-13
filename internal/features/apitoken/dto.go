package apitoken

import "time"

// DeviceToken is the persisted metadata; the secret itself is never returned
// again after creation.
type DeviceToken struct {
	ID            int64
	PublicID      string
	UserID        int64
	Name          string
	Label         string
	Platform      string
	Scopes        []string
	CreatedAt     time.Time
	LastUsedAt    *time.Time
	LastIP        string
	RevokedAt     *time.Time
	RotatedFromID *int64
}

// Created carries the one-time plaintext token next to its metadata.
type Created struct {
	Token  string      `json:"token"`
	Device DeviceToken `json:"device"`
}

type CreateRequest struct {
	Name     string   `json:"name"`
	Label    string   `json:"label,omitempty"`
	Platform string   `json:"platform"`
	Scopes   []string `json:"scopes,omitempty"`
}

type DeviceResponse struct {
	PublicID      string   `json:"public_id"`
	Name          string   `json:"name"`
	Label         string   `json:"label"`
	Platform      string   `json:"platform"`
	Scopes        []string `json:"scopes"`
	CreatedAt     string   `json:"created_at"`
	LastUsedAt    *string  `json:"last_used_at"`
	LastIP        string   `json:"last_ip"`
	RevokedAt     *string  `json:"revoked_at"`
	RotatedFromID *int64   `json:"rotated_from_id"`
}

type CreatedResponse struct {
	Token  string         `json:"token"`
	Device DeviceResponse `json:"device"`
}

type PairingRequest struct {
	Platform string   `json:"platform"`
	Label    string   `json:"label,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
}

type PairingCreatedResponse struct {
	Code      string   `json:"code"`
	ExpiresAt string   `json:"expires_at"`
	Scopes    []string `json:"scopes"`
}

type ClaimRequest struct {
	Code       string `json:"code"`
	DeviceName string `json:"device_name"`
}

type PairingUserResponse struct {
	PublicID    string `json:"public_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

type PairingBudgetResponse struct {
	PublicID string `json:"public_id"`
	Name     string `json:"name"`
}

type ClaimResponse struct {
	Token  string                `json:"token"`
	User   PairingUserResponse   `json:"user"`
	Budget PairingBudgetResponse `json:"budget"`
	Scopes []string              `json:"scopes"`
	Device DeviceResponse        `json:"device"`
}

type Pairing struct {
	ID         int64
	PublicID   string
	UserID     int64
	BudgetID   int64
	Platform   string
	Label      string
	Scopes     []string
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	Attempts   int
	CreatedAt  time.Time
}

type PairingResponse struct {
	PublicID  string   `json:"public_id"`
	Platform  string   `json:"platform"`
	Label     string   `json:"label"`
	Scopes    []string `json:"scopes"`
	ExpiresAt string   `json:"expires_at"`
	CreatedAt string   `json:"created_at"`
}

type PairingListResponse struct {
	Items []PairingResponse `json:"items"`
}

type BudgetRef struct {
	ID       int64
	PublicID string
	Name     string
}

type Identity struct {
	UserPublicID   string
	Username       string
	DisplayName    string
	BudgetPublicID string
	BudgetName     string
}

func (p Pairing) Response() PairingResponse {
	return PairingResponse{
		PublicID:  p.PublicID,
		Platform:  p.Platform,
		Label:     p.Label,
		Scopes:    p.Scopes,
		ExpiresAt: p.ExpiresAt.UTC().Format(time.RFC3339),
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func toResponse(token DeviceToken) DeviceResponse {
	response := DeviceResponse{
		PublicID:   token.PublicID,
		Name:       token.Name,
		Label:      token.Label,
		Platform:   token.Platform,
		Scopes:     token.Scopes,
		CreatedAt:  token.CreatedAt.UTC().Format(time.RFC3339),
		LastUsedAt: formatOptional(token.LastUsedAt),
		LastIP:     token.LastIP,
		RevokedAt:  formatOptional(token.RevokedAt),
	}
	response.RotatedFromID = token.RotatedFromID
	return response
}

func formatOptional(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
}
