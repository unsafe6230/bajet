package backup

import (
	"context"
	"database/sql"
	"sync/atomic"
	"time"

	"bajet/internal/platform/clock"
)

// Service owns the one backup slot and the backup directory.
type Service struct {
	db         *sql.DB
	dbPath     string
	dataDir    string
	backupsDir string
	version    string
	now        func() time.Time
	recorder   Recorder
	busy       atomic.Bool
}

type Options struct {
	DB         *sql.DB
	DBPath     string
	DataDir    string
	BackupsDir string
	Version    string
	Now        func() time.Time
	Recorder   Recorder
}

func NewService(options Options) *Service {
	now := options.Now
	if now == nil {
		now = clock.System
	}
	return &Service{
		db:         options.DB,
		dbPath:     options.DBPath,
		dataDir:    options.DataDir,
		backupsDir: options.BackupsDir,
		version:    options.Version,
		now:        now,
		recorder:   options.Recorder,
	}
}

// Begin reserves the single backup slot. It exists so a handler can answer 409
// without racing a job that has already started.
func (s *Service) Begin() (func(), bool) {
	if !s.busy.CompareAndSwap(false, true) {
		return nil, false
	}
	return func() { s.busy.Store(false) }, true
}

func (s *Service) Running() bool { return s.busy.Load() }

// Start writes one archive into DATA_DIR/backups and returns what landed on
// disk. Only one job may hold the slot; a second caller gets ErrRunning.
func (s *Service) Start(ctx context.Context, actor Actor) (File, error) {
	release, ok := s.Begin()
	if !ok {
		return File{}, ErrRunning
	}
	defer release()
	target, err := s.outputPath("")
	if err != nil {
		return File{}, err
	}
	return s.writeTarget(ctx, target, actor)
}

// WriteTo writes a backup archive to an explicit path. The CLI uses this for
// `--out`; the HTTP job uses Start and DATA_DIR/backups.
func (s *Service) WriteTo(ctx context.Context, out string, actor Actor) (File, error) {
	target, err := s.outputPath(out)
	if err != nil {
		return File{}, err
	}
	return s.writeTarget(ctx, target, actor)
}
