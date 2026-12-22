package sitesettings

import (
	"context"
	"net/url"
	"strings"
	"time"

	"bajet/internal/platform/clock"
)

type Service struct {
	repo    Repository
	now     func() time.Time
	baseURL string
}

func NewService(repo Repository, now func() time.Time, baseURL string) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{
		repo:    repo,
		now:     now,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (s *Service) Get(ctx context.Context) (Settings, error) {
	stored, err := s.repo.Get(ctx)
	if err != nil {
		return Settings{}, err
	}
	return normalizeSettings(stored), nil
}

func (s *Service) Admin(ctx context.Context) (AdminResponse, error) {
	settings, err := s.Get(ctx)
	if err != nil {
		return AdminResponse{}, err
	}
	providers := make(map[string]ProviderResponse, len(settings.Providers))
	for _, provider := range settings.Providers {
		providers[provider.Provider] = ProviderResponse{
			Enabled:         provider.Enabled,
			ClientID:        provider.ClientID,
			IssuerURL:       provider.IssuerURL,
			Scopes:          provider.Scopes,
			TeamID:          provider.AppleTeamID,
			KeyID:           provider.AppleKeyID,
			HasClientSecret: provider.ClientSecret != "",
			HasPrivateKey:   provider.ApplePrivateKey != "",
			RedirectURL:     s.redirectURL(provider.Provider),
		}
	}
	return AdminResponse{
		PublicRegistration: settings.PublicRegistration,
		Providers:          providers,
	}, nil
}

func (s *Service) Public(ctx context.Context) (PublicResponse, error) {
	settings, err := s.Get(ctx)
	if err != nil {
		return PublicResponse{}, err
	}
	providers := make([]PublicProvider, 0, len(settings.Providers))
	for _, provider := range settings.Providers {
		if providerReady(provider) {
			providers = append(providers, PublicProvider{ID: provider.Provider})
		}
	}
	return PublicResponse{
		PublicRegistration: settings.PublicRegistration,
		Providers:          providers,
	}, nil
}

func (s *Service) Update(ctx context.Context, request UpdateRequest) (AdminResponse, error) {
	current, err := s.Get(ctx)
	if err != nil {
		return AdminResponse{}, err
	}
	next, err := applyUpdate(current, request)
	if err != nil {
		return AdminResponse{}, err
	}
	if err := validateSettings(next); err != nil {
		return AdminResponse{}, err
	}
	if err := s.repo.Save(ctx, next, s.now().UTC()); err != nil {
		return AdminResponse{}, err
	}
	return s.Admin(ctx)
}

func (s *Service) Provider(ctx context.Context, name string) (OAuthProvider, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !knownProvider(name) {
		return OAuthProvider{}, ErrUnknownProvider
	}
	settings, err := s.Get(ctx)
	if err != nil {
		return OAuthProvider{}, err
	}
	for _, provider := range settings.Providers {
		if provider.Provider == name {
			return provider, nil
		}
	}
	return OAuthProvider{}, ErrUnknownProvider
}

func (s *Service) PublicRegistration(ctx context.Context) (bool, error) {
	settings, err := s.Get(ctx)
	if err != nil {
		return false, err
	}
	return settings.PublicRegistration, nil
}

func normalizeSettings(stored Settings) Settings {
	byName := make(map[string]OAuthProvider, len(stored.Providers))
	for _, provider := range stored.Providers {
		if knownProvider(provider.Provider) {
			byName[provider.Provider] = normalizeProvider(provider)
		}
	}
	providers := make([]OAuthProvider, 0, len(ProviderNames))
	for _, name := range ProviderNames {
		provider, ok := byName[name]
		if !ok {
			provider = OAuthProvider{Provider: name}
		}
		provider.Scopes = defaultScopesIfEmpty(provider.Scopes, name)
		providers = append(providers, provider)
	}
	return Settings{
		PublicRegistration: stored.PublicRegistration,
		Providers:          providers,
	}
}

func normalizeProvider(provider OAuthProvider) OAuthProvider {
	provider.Provider = strings.ToLower(strings.TrimSpace(provider.Provider))
	provider.ClientID = strings.TrimSpace(provider.ClientID)
	provider.IssuerURL = strings.TrimSpace(provider.IssuerURL)
	provider.Scopes = strings.TrimSpace(provider.Scopes)
	provider.AppleTeamID = strings.TrimSpace(provider.AppleTeamID)
	provider.AppleKeyID = strings.TrimSpace(provider.AppleKeyID)
	provider.ApplePrivateKey = strings.TrimSpace(provider.ApplePrivateKey)
	return provider
}

func defaultScopesIfEmpty(scopes, provider string) string {
	if scopes != "" {
		return scopes
	}
	return defaultScopes(provider)
}

func applyUpdate(current Settings, request UpdateRequest) (Settings, error) {
	next := normalizeSettings(current)
	if request.PublicRegistration != nil {
		next.PublicRegistration = *request.PublicRegistration
	}
	for name, change := range request.Providers {
		name = strings.ToLower(strings.TrimSpace(name))
		if !knownProvider(name) {
			return Settings{}, ErrUnknownProvider
		}
		next.Providers = applyProviderChange(next.Providers, name, change)
	}
	return normalizeSettings(next), nil
}

func applyProviderChange(
	providers []OAuthProvider,
	name string,
	change ProviderRequest,
) []OAuthProvider {
	for index := range providers {
		if providers[index].Provider == name {
			providers[index] = mergeProvider(providers[index], change)
			return providers
		}
	}
	return providers
}

func mergeProvider(existing OAuthProvider, change ProviderRequest) OAuthProvider {
	if change.Enabled != nil {
		existing.Enabled = *change.Enabled
	}
	existing.ClientID = applyString(existing.ClientID, change.ClientID)
	existing.IssuerURL = applyString(existing.IssuerURL, change.IssuerURL)
	existing.Scopes = applyString(existing.Scopes, change.Scopes)
	existing.AppleTeamID = applyString(existing.AppleTeamID, change.TeamID)
	existing.AppleKeyID = applyString(existing.AppleKeyID, change.KeyID)
	existing.ClientSecret = applySecret(existing.ClientSecret, change.ClientSecret)
	existing.ApplePrivateKey = applySecret(existing.ApplePrivateKey, change.PrivateKey)
	return normalizeProvider(existing)
}

func applyString(existing string, change *string) string {
	if change == nil {
		return existing
	}
	return strings.TrimSpace(*change)
}

// applySecret treats an empty value as "keep the stored secret" because the
// admin API never returns secrets to the browser.
func applySecret(existing string, change *string) string {
	if change == nil || strings.TrimSpace(*change) == "" {
		return existing
	}
	return strings.TrimSpace(*change)
}

func validateSettings(settings Settings) error {
	for _, provider := range settings.Providers {
		if err := validateProvider(provider); err != nil {
			return err
		}
	}
	return nil
}

func validateProvider(provider OAuthProvider) error {
	if !provider.Enabled {
		return nil
	}
	if provider.ClientID == "" {
		return ErrInvalid
	}
	switch provider.Provider {
	case ProviderGoogle:
		if provider.ClientSecret == "" {
			return ErrInvalid
		}
	case ProviderOIDC:
		if provider.ClientSecret == "" || !validIssuer(provider.IssuerURL) {
			return ErrInvalid
		}
	case ProviderApple:
		if provider.AppleTeamID == "" || provider.AppleKeyID == "" ||
			provider.ApplePrivateKey == "" {
			return ErrInvalid
		}
	}
	return nil
}

func validIssuer(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func providerReady(provider OAuthProvider) bool {
	return provider.Enabled && validateProvider(provider) == nil
}

func (s *Service) redirectURL(provider string) string {
	if s.baseURL == "" {
		return "/api/v1/auth/oauth/" + provider + "/callback"
	}
	return s.baseURL + "/api/v1/auth/oauth/" + provider + "/callback"
}
