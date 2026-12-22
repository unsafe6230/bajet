package sitesettings

import (
	"context"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu       sync.Mutex
	settings Settings
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (r *MemoryRepository) Get(_ context.Context) (Settings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneSettings(r.settings), nil
}

func (r *MemoryRepository) Save(_ context.Context, settings Settings, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.settings = cloneSettings(settings)
	return nil
}

func cloneSettings(settings Settings) Settings {
	providers := make([]OAuthProvider, len(settings.Providers))
	copy(providers, settings.Providers)
	return Settings{
		PublicRegistration: settings.PublicRegistration,
		Providers:          providers,
	}
}
