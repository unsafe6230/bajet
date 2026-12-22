// Package sitesettings stores administrator-controlled site options and the
// OAuth provider configuration used by the login flow.
package sitesettings

const (
	ProviderOIDC   = "oidc"
	ProviderGoogle = "google"
	ProviderApple  = "apple"
)

var ProviderNames = []string{ProviderOIDC, ProviderGoogle, ProviderApple}

func knownProvider(name string) bool {
	switch name {
	case ProviderOIDC, ProviderGoogle, ProviderApple:
		return true
	default:
		return false
	}
}

func defaultScopes(provider string) string {
	switch provider {
	case ProviderGoogle:
		return "openid email profile"
	case ProviderApple:
		return "name email"
	default:
		return "openid email profile"
	}
}
