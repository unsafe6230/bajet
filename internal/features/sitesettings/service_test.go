package sitesettings

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPublicRegistrationDefaultsToClosed(t *testing.T) {
	service := NewService(
		NewMemoryRepository(),
		func() time.Time { return time.Unix(0, 0) },
		"https://bajet.test",
	)
	enabled, err := service.PublicRegistration(context.Background())
	if err != nil {
		t.Fatalf("public registration: %v", err)
	}
	if enabled {
		t.Fatal("public registration must default to closed")
	}
}

func TestUpdateKeepsStoredSecretsWhenBlank(t *testing.T) {
	service := NewService(
		NewMemoryRepository(),
		func() time.Time { return time.Unix(0, 0) },
		"https://bajet.test",
	)
	ctx := context.Background()
	enabled := true
	secret := "google-secret"
	if _, err := service.Update(ctx, UpdateRequest{
		PublicRegistration: &enabled,
		Providers: map[string]ProviderRequest{
			ProviderGoogle: {
				Enabled:      &enabled,
				ClientID:     stringPtr("google-client"),
				ClientSecret: &secret,
			},
		},
	}); err != nil {
		t.Fatalf("initial update: %v", err)
	}
	blank := ""
	if _, err := service.Update(ctx, UpdateRequest{
		Providers: map[string]ProviderRequest{
			ProviderGoogle: {ClientSecret: &blank},
		},
	}); err != nil {
		t.Fatalf("second update: %v", err)
	}
	provider, err := service.Provider(ctx, ProviderGoogle)
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if provider.ClientSecret != "google-secret" {
		t.Fatalf("secret=%q", provider.ClientSecret)
	}
}

func TestEnabledProviderRequiresConfiguration(t *testing.T) {
	service := NewService(
		NewMemoryRepository(),
		func() time.Time { return time.Unix(0, 0) },
		"https://bajet.test",
	)
	enabled := true
	_, err := service.Update(context.Background(), UpdateRequest{
		Providers: map[string]ProviderRequest{
			ProviderOIDC: {Enabled: &enabled, ClientID: stringPtr("client")},
		},
	})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("error=%v", err)
	}
}

func TestPublicListsOnlyReadyProviders(t *testing.T) {
	service := NewService(
		NewMemoryRepository(),
		func() time.Time { return time.Unix(0, 0) },
		"https://bajet.test",
	)
	enabled := true
	secret := "secret"
	_, err := service.Update(context.Background(), UpdateRequest{
		Providers: map[string]ProviderRequest{
			ProviderOIDC: {
				Enabled:      &enabled,
				ClientID:     stringPtr("client"),
				ClientSecret: &secret,
				IssuerURL:    stringPtr("https://issuer.example"),
			},
		},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	public, err := service.Public(context.Background())
	if err != nil {
		t.Fatalf("public: %v", err)
	}
	if len(public.Providers) != 1 || public.Providers[0].ID != ProviderOIDC {
		t.Fatalf("providers=%+v", public.Providers)
	}
}

func stringPtr(value string) *string { return &value }
