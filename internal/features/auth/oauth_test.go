package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/markbates/goth"
)

type stubSettings struct {
	publicRegistration bool
	providers          map[string]OAuthProviderConfig
}

func (s stubSettings) PublicRegistration(context.Context) (bool, error) {
	return s.publicRegistration, nil
}

func (s stubSettings) Provider(_ context.Context, name string) (OAuthProviderConfig, error) {
	provider, ok := s.providers[name]
	if !ok {
		return OAuthProviderConfig{}, errors.New("missing provider")
	}
	return provider, nil
}

func newOAuthService(settings Settings) *Service {
	now := func() time.Time { return time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC) }
	return NewService(NewMemoryRepository(), NewLockout(now, MaxFailures, Window), now).
		WithOAuth(settings, "https://bajet.test")
}

func TestRegisterRequiresPublicRegistration(t *testing.T) {
	service := newOAuthService(stubSettings{})
	_, err := service.Register(context.Background(), RegisterRequest{
		Username: "siti", DisplayName: "Siti", Password: "kata-sandi-panjang",
	}, "10.0.0.1")
	if !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("error=%v", err)
	}
}

func TestRegisterCreatesActiveNonAdmin(t *testing.T) {
	service := newOAuthService(stubSettings{publicRegistration: true})
	session, err := service.Register(context.Background(), RegisterRequest{
		Username: "Siti", DisplayName: "Siti", Password: "kata-sandi-panjang",
	}, "10.0.0.1")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if session.Username != "siti" || session.IsAdmin {
		t.Fatalf("session=%+v", session)
	}
	_, err = service.Register(context.Background(), RegisterRequest{
		Username: "siti", DisplayName: "Siti Lain", Password: "kata-sandi-panjang",
	}, "10.0.0.1")
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("duplicate error=%v", err)
	}
}

func TestOAuthLoginCreatesAccountOnlyWhenRegistrationOpen(t *testing.T) {
	oauthUser := goth.User{UserID: "google-123", Email: "budi@example.com", Name: "Budi"}
	closed := newOAuthService(stubSettings{})
	_, err := closed.OAuthLogin(context.Background(), "google", oauthUser, "10.0.0.1")
	if !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("closed error=%v", err)
	}
	open := newOAuthService(stubSettings{publicRegistration: true})
	first, err := open.OAuthLogin(context.Background(), "google", oauthUser, "10.0.0.1")
	if err != nil {
		t.Fatalf("first login: %v", err)
	}
	second, err := open.OAuthLogin(context.Background(), "google", oauthUser, "10.0.0.1")
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if first.UserID != second.UserID || first.Username != "budi" {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
}

func TestProviderConfiguredRequiresCredentials(t *testing.T) {
	if providerConfigured(OAuthProviderConfig{Provider: "google", Enabled: true}) {
		t.Fatal("google without secret must not be ready")
	}
	if !providerConfigured(OAuthProviderConfig{
		Provider: "google", Enabled: true, ClientID: "id", ClientSecret: "secret",
	}) {
		t.Fatal("configured google must be ready")
	}
	if got := discoveryURL(
		"https://issuer.example/",
	); got != "https://issuer.example/.well-known/openid-configuration" {
		t.Fatalf("discovery=%q", got)
	}
}
