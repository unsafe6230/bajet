package sitesettings

import (
	"context"
	"time"
)

type Repository interface {
	Get(ctx context.Context) (Settings, error)
	Save(ctx context.Context, settings Settings, at time.Time) error
}
