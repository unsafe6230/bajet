package config

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"bajet/internal/pkg/assert"
)

type DatabaseConfig struct {
	Path string
}

func (c *DatabaseConfig) Load() {
	c.Path = strings.TrimSpace(env("DB_PATH", ""))
}

func (c DatabaseConfig) Validate() error {
	if c.Path == "" {
		return nil
	}
	if strings.ContainsAny(c.Path, "?#") {
		return fmt.Errorf("DB_PATH must be a filesystem path without a query string")
	}
	return nil
}

// DataDir resolves APP_DATA_DIR once so every consumer agrees on it.
func DataDir() string {
	return strings.TrimSuffix(env("APP_DATA_DIR", "data"), "/")
}

// FilePath returns the database file, defaulting under APP_DATA_DIR.
func (c DatabaseConfig) FilePath(dataDir string) string {
	if c.Path != "" {
		return c.Path
	}
	return filepath.Join(dataDir, "bajet.db")
}

type LogConfig struct {
	Level string
}

func (c *LogConfig) Load() {
	c.Level = strings.ToLower(strings.TrimSpace(env("LOG_LEVEL", "info")))
}

func (c LogConfig) Validate() error {
	switch c.Level {
	case "debug", "info", "warn", "error":
		return nil
	}
	return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
}

type SecurityConfig struct {
	CookieSecure   bool
	CookieSameSite string
	CSRFEnabled    bool
	SessionTimeout time.Duration
}

func (c *SecurityConfig) Load() {
	c.CookieSecure = assert.OK(envBool("SECURITY_COOKIE_SECURE", isProduction()))
	c.CookieSameSite = env("SECURITY_COOKIE_SAME_SITE", "Lax")
	c.CSRFEnabled = assert.OK(envBool("SECURITY_CSRF_ENABLED", true))
	c.SessionTimeout = assert.OK(envDuration("SESSION_IDLE_TIMEOUT", 24*time.Hour))
}

func (c SecurityConfig) Validate() error {
	switch strings.ToLower(c.CookieSameSite) {
	case "lax", "strict", "none", "disabled":
	default:
		return fmt.Errorf("SECURITY_COOKIE_SAME_SITE must be Lax, Strict, None, or Disabled")
	}
	if strings.EqualFold(c.CookieSameSite, "none") && !c.CookieSecure {
		return fmt.Errorf("SECURITY_COOKIE_SECURE is required when SECURITY_COOKIE_SAME_SITE=None")
	}
	if c.SessionTimeout <= 0 {
		return fmt.Errorf("SESSION_IDLE_TIMEOUT must be positive")
	}
	return nil
}

type IngestConfig struct {
	MaxBytes int64
}

func (c *IngestConfig) Load() {
	maxBytes := assert.OK(envInt("INGEST_MAX_BYTES", 16*1024*1024))
	c.MaxBytes = int64(maxBytes)
}

func (c IngestConfig) Validate() error {
	if c.MaxBytes < 1 {
		return fmt.Errorf("INGEST_MAX_BYTES must be positive")
	}
	const hardCeiling = 64 * 1024 * 1024
	if c.MaxBytes > hardCeiling {
		return fmt.Errorf("INGEST_MAX_BYTES must not exceed %d", hardCeiling)
	}
	return nil
}

type ImportConfig struct {
	Workers  int
	MaxBytes int64
}

func (c *ImportConfig) Load() {
	c.Workers = assert.OK(envInt("APP_IMPORT_WORKERS", 2))
	c.MaxBytes = int64(assert.OK(envInt("APP_IMPORT_MAX_BYTES", 16*1024*1024)))
}

func (c ImportConfig) Validate() error {
	if c.Workers < 1 || c.Workers > 16 {
		return fmt.Errorf("APP_IMPORT_WORKERS must be between 1 and 16")
	}
	if c.MaxBytes < 1 {
		return fmt.Errorf("APP_IMPORT_MAX_BYTES must be positive")
	}
	const hardCeiling = 64 * 1024 * 1024
	if c.MaxBytes > hardCeiling {
		return fmt.Errorf("APP_IMPORT_MAX_BYTES must not exceed %d", hardCeiling)
	}
	return nil
}
