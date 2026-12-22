package sitesettings

type OAuthProvider struct {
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

type Settings struct {
	PublicRegistration bool
	Providers          []OAuthProvider
}

type ProviderRequest struct {
	Enabled      *bool   `json:"enabled,omitempty"`
	ClientID     *string `json:"client_id,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
	IssuerURL    *string `json:"issuer_url,omitempty"`
	Scopes       *string `json:"scopes,omitempty"`
	TeamID       *string `json:"team_id,omitempty"`
	KeyID        *string `json:"key_id,omitempty"`
	PrivateKey   *string `json:"private_key,omitempty"`
}

type UpdateRequest struct {
	PublicRegistration *bool                      `json:"public_registration,omitempty"`
	Providers          map[string]ProviderRequest `json:"providers,omitempty"`
}

type ProviderResponse struct {
	Enabled         bool   `json:"enabled"`
	ClientID        string `json:"client_id"`
	IssuerURL       string `json:"issuer_url,omitempty"`
	Scopes          string `json:"scopes"`
	TeamID          string `json:"team_id,omitempty"`
	KeyID           string `json:"key_id,omitempty"`
	HasClientSecret bool   `json:"has_client_secret"`
	HasPrivateKey   bool   `json:"has_private_key"`
	RedirectURL     string `json:"redirect_url"`
}

type AdminResponse struct {
	PublicRegistration bool                        `json:"public_registration"`
	Providers          map[string]ProviderResponse `json:"providers"`
}

type PublicProvider struct {
	ID string `json:"id"`
}

type PublicResponse struct {
	PublicRegistration bool             `json:"public_registration"`
	Providers          []PublicProvider `json:"providers"`
}
