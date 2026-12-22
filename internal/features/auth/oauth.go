package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/pkg/publicid"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/openidConnect"
)

const oauthStateBytes = 32

// Settings is the narrow view auth needs from site settings.
type Settings interface {
	PublicRegistration(ctx context.Context) (bool, error)
	Provider(ctx context.Context, name string) (OAuthProviderConfig, error)
}

func (s *Service) BeginOAuth(ctx context.Context, name string) (OAuthBegin, error) {
	config, err := s.providerConfig(ctx, name)
	if err != nil {
		return OAuthBegin{}, err
	}
	provider, err := s.buildProvider(config)
	if err != nil {
		return OAuthBegin{}, ErrProviderUnavailable
	}
	state, err := randomState()
	if err != nil {
		return OAuthBegin{}, err
	}
	session, err := provider.BeginAuth(state)
	if err != nil {
		return OAuthBegin{}, err
	}
	authURL, err := session.GetAuthURL()
	if err != nil {
		return OAuthBegin{}, err
	}
	return OAuthBegin{
		URL:      authURL,
		State:    state,
		Provider: config.Provider,
		Session:  session.Marshal(),
	}, nil
}

func (s *Service) CompleteOAuth(
	ctx context.Context,
	name, rawSession string,
	params url.Values,
	client string,
) (Session, error) {
	config, err := s.providerConfig(ctx, name)
	if err != nil {
		return Session{}, err
	}
	provider, err := s.buildProvider(config)
	if err != nil {
		return Session{}, ErrProviderUnavailable
	}
	session, err := provider.UnmarshalSession(rawSession)
	if err != nil {
		return Session{}, ErrOAuthState
	}
	if _, err := session.Authorize(provider, params); err != nil {
		return Session{}, ErrOAuthFailed
	}
	user, err := provider.FetchUser(session)
	if err != nil {
		return Session{}, ErrOAuthFailed
	}
	return s.OAuthLogin(ctx, config.Provider, user, client)
}

func (s *Service) OAuthLogin(
	ctx context.Context,
	provider string,
	oauthUser goth.User,
	client string,
) (Session, error) {
	subject := strings.TrimSpace(oauthUser.UserID)
	if subject == "" {
		return Session{}, ErrOAuthFailed
	}
	user, err := s.repo.FindOAuthUser(ctx, provider, subject)
	if errors.Is(err, ErrOAuthIdentityNotFound) {
		user, err = s.createOAuthUser(ctx, provider, oauthUser, subject)
	}
	if err != nil {
		return Session{}, err
	}
	if !user.IsActive || user.Deleted {
		return Session{}, ErrAccountInactive
	}
	if err := s.repo.TouchLastLogin(ctx, user.ID, s.now().UTC()); err != nil {
		return Session{}, err
	}
	s.recordOAuthLogin(ctx, client, user, provider)
	return sessionFromUser(user), nil
}

func (s *Service) createOAuthUser(
	ctx context.Context,
	provider string,
	oauthUser goth.User,
	subject string,
) (LoginUser, error) {
	allowed, err := s.registrationAllowed(ctx)
	if err != nil {
		return LoginUser{}, err
	}
	if !allowed {
		return LoginUser{}, ErrRegistrationClosed
	}
	for attempt := 0; attempt < 5; attempt++ {
		username := oauthUsername(provider, oauthUser, attempt)
		taken, err := s.repo.UsernameTaken(ctx, username)
		if err != nil {
			return LoginUser{}, err
		}
		if taken {
			continue
		}
		user, err := s.repo.CreateOAuthUser(ctx, OAuthUserInput{
			PublicID:    mustPublicID(),
			Username:    username,
			DisplayName: oauthDisplayName(oauthUser, username),
			Locale:      "id",
			Provider:    provider,
			Subject:     subject,
			Email:       strings.TrimSpace(oauthUser.Email),
			At:          s.now().UTC(),
		})
		if errors.Is(err, ErrUsernameTaken) {
			continue
		}
		return user, err
	}
	return LoginUser{}, ErrUsernameTaken
}

func (s *Service) providerConfig(
	ctx context.Context,
	name string,
) (OAuthProviderConfig, error) {
	if s.settings == nil {
		return OAuthProviderConfig{}, ErrProviderUnavailable
	}
	config, err := s.settings.Provider(ctx, strings.ToLower(strings.TrimSpace(name)))
	if err != nil {
		return OAuthProviderConfig{}, ErrProviderUnavailable
	}
	if !providerConfigured(config) {
		return OAuthProviderConfig{}, ErrProviderUnavailable
	}
	return config, nil
}

func providerConfigured(config OAuthProviderConfig) bool {
	if !config.Enabled || config.ClientID == "" {
		return false
	}
	switch config.Provider {
	case "google":
		return config.ClientSecret != ""
	case "oidc":
		return config.ClientSecret != "" && config.IssuerURL != ""
	case "apple":
		return config.AppleTeamID != "" && config.AppleKeyID != "" &&
			config.ApplePrivateKey != ""
	default:
		return false
	}
}

func (s *Service) buildProvider(config OAuthProviderConfig) (goth.Provider, error) {
	callback := s.baseURL + "/api/v1/auth/oauth/" + config.Provider + "/callback"
	scopes := strings.Fields(config.Scopes)
	switch config.Provider {
	case "google":
		return google.New(config.ClientID, config.ClientSecret, callback, scopes...), nil
	case "oidc":
		discovery := discoveryURL(config.IssuerURL)
		return openidConnect.New(
			config.ClientID,
			config.ClientSecret,
			callback,
			discovery,
			scopes...)
	case "apple":
		secret, err := apple.MakeSecret(apple.SecretParams{
			PKCS8PrivateKey: config.ApplePrivateKey,
			TeamId:          config.AppleTeamID,
			KeyId:           config.AppleKeyID,
			ClientId:        config.ClientID,
			Iat:             int(s.now().Unix()),
			Exp:             int(s.now().Add(10 * time.Minute).Unix()),
		})
		if err != nil {
			return nil, err
		}
		return apple.New(config.ClientID, *secret, callback, nil, scopes...), nil
	default:
		return nil, ErrProviderUnavailable
	}
}

func discoveryURL(issuer string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(issuer), "/")
	if strings.HasSuffix(trimmed, "/.well-known/openid-configuration") {
		return trimmed
	}
	return trimmed + "/.well-known/openid-configuration"
}

func randomState() (string, error) {
	raw := make([]byte, oauthStateBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func mustPublicID() string {
	id, _ := publicid.New()
	return id
}

func oauthDisplayName(oauthUser goth.User, fallback string) string {
	name := strings.TrimSpace(oauthUser.Name)
	if name == "" {
		name = strings.TrimSpace(oauthUser.NickName)
	}
	if name == "" {
		name = fallback
	}
	if len(name) > 80 {
		name = name[:80]
	}
	return name
}

func oauthUsername(provider string, oauthUser goth.User, attempt int) string {
	base := strings.ToLower(strings.TrimSpace(oauthUser.Email))
	if at := strings.IndexByte(base, '@'); at > 0 {
		base = base[:at]
	}
	base = sanitizeUsername(base)
	if len(base) < 3 {
		base = provider + "-user"
	}
	if len(base) > 24 {
		base = base[:24]
	}
	if attempt == 0 {
		return base
	}
	suffix := sanitizeUsername(shortID())
	if suffix == "" {
		suffix = "user"
	}
	candidate := base + "-" + suffix
	if len(candidate) > 32 {
		candidate = candidate[:32]
	}
	return candidate
}

func sanitizeUsername(raw string) string {
	var builder strings.Builder
	for _, char := range raw {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') ||
			char == '.' || char == '_' || char == '-' {
			builder.WriteRune(char)
		}
	}
	return strings.Trim(builder.String(), ".-_")
}

func shortID() string {
	id, err := publicid.New()
	if err != nil || len(id) < 4 {
		return ""
	}
	return id[len(id)-4:]
}

func (s *Service) recordOAuthLogin(
	ctx context.Context,
	client string,
	user LoginUser,
	provider string,
) {
	if s.audit == nil {
		return
	}
	actor := user.ID
	s.audit.Record(ctx, audit.Event{
		ActorUserID: &actor,
		Action:      audit.ActionLogin,
		Target:      user.Username,
		IP:          client,
		Detail:      map[string]any{"provider": provider},
	})
}
