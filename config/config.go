// Package config loads and validates the application configuration.
package config

import "bajet/internal/pkg/assert"

// Configuration is one application configuration section.
type Configuration interface {
	Load()
	Validate() error
}

type Config struct {
	App      AppConfig
	DB       DatabaseConfig
	Log      LogConfig
	Security SecurityConfig
	Ingest   IngestConfig
	Import   ImportConfig
}

// Load reads and validates every configuration section. Invalid configuration
// causes an immediate panic before the application starts.
func Load() Config {
	var cfg Config
	sections := []Configuration{
		&cfg.App,
		&cfg.DB,
		&cfg.Log,
		&cfg.Security,
		&cfg.Ingest,
		&cfg.Import,
	}
	for _, section := range sections {
		section.Load()
		assert.NoError(section.Validate())
	}
	return cfg
}
