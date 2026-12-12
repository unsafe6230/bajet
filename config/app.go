package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"bajet/internal/pkg/assert"
)

const environmentProduction = "production"

type AppConfig struct {
	Name        string
	Env         string
	Addr        string
	BaseURL     string
	DataDir     string
	AutoMigrate bool
	TrustProxy  bool
	TimeZone    string
}

func (c *AppConfig) Load() {
	c.Name = env("APP_NAME", "Bajet")
	c.Env = strings.ToLower(strings.TrimSpace(env("APP_ENV", "development")))
	c.Addr = env("APP_ADDR", ":8080")
	c.BaseURL = env("APP_BASE_URL", defaultBaseURL(c.Env))
	c.DataDir = strings.TrimSuffix(env("APP_DATA_DIR", "data"), "/")
	c.TrustProxy = assert.OK(envBool("APP_TRUST_PROXY", false))
	c.TimeZone = env("APP_TIMEZONE", "Asia/Jakarta")
	defaultAutoMigrate := c.Env != environmentProduction
	c.AutoMigrate = assert.OK(envBool("APP_AUTO_MIGRATE", defaultAutoMigrate))
}

func (c AppConfig) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("APP_NAME is required")
	}
	switch c.Env {
	case "development", "test", "staging", environmentProduction:
	default:
		return fmt.Errorf("APP_ENV must be one of development, test, staging, or production")
	}
	if err := validateAddr("APP_ADDR", c.Addr); err != nil {
		return err
	}
	if err := validateURL("APP_BASE_URL", c.BaseURL, false); err != nil {
		return err
	}
	if c.DataDir == "" {
		return fmt.Errorf("APP_DATA_DIR is required")
	}
	if _, err := time.LoadLocation(c.TimeZone); err != nil {
		return fmt.Errorf("APP_TIMEZONE %q is not a known location: %w", c.TimeZone, err)
	}
	return nil
}

// defaultBaseURL is the browser origin that WebAuthn checks against. In
// development the SPA is served by Vite on 5173 and proxies /api to the app.
func defaultBaseURL(environment string) string {
	if environment == "production" || environment == "staging" {
		return "http://localhost:8080"
	}
	return "http://localhost:5173"
}

func isProduction() bool {
	return strings.EqualFold(
		strings.TrimSpace(env("APP_ENV", "development")),
		environmentProduction,
	)
}

func validateAddr(name, raw string) error {
	_, port, err := net.SplitHostPort(raw)
	if err != nil {
		return fmt.Errorf("%s must be host:port: %w", name, err)
	}
	parsed, err := net.LookupPort("tcp", port)
	if err != nil || parsed < 1 || parsed > 65535 {
		return fmt.Errorf("%s has an invalid port", name)
	}
	return nil
}

func validateURL(name, raw string, requireHTTPS bool) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%s must be an absolute URL", name)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s must use http or https", name)
	}
	if requireHTTPS && parsed.Scheme != "https" {
		return fmt.Errorf("%s must use HTTPS in production", name)
	}
	return nil
}
