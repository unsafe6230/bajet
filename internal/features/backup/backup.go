// Package backup writes and restores the single-file operating backup: a
// consistent SQLite snapshot, the attachment directory, and a manifest that
// makes every byte verifiable before it is installed.
package backup

import (
	"context"
	"errors"
	"regexp"

	"bajet/internal/features/audit"
)

var (
	ErrRunning          = errors.New("backup: job lain sedang berjalan")
	ErrSchemaNewer      = errors.New("backup_dari_versi_lebih_baru")
	ErrTargetNotEmpty   = errors.New("backup: direktori tujuan sudah berisi data")
	ErrInvalidArchive   = errors.New("backup: arsip tidak valid")
	ErrNotFound         = errors.New("backup: berkas tidak ditemukan")
	ErrInvalidFilename  = errors.New("backup: nama berkas tidak valid")
	ErrUnsupportedMode  = errors.New("backup: hanya mode --online yang didukung")
	ErrManifestMismatch = errors.New("backup: checksum tidak cocok")
)

const (
	FormatVersion = 1

	databaseEntry = "bajet.db"
	manifestEntry = "manifest.json"
	backupPattern = `^bajet-backup-\d{8}-\d{6}\.tar\.gz$`
	backupLayout  = "20060102-150405"
)

var backupName = regexp.MustCompile(backupPattern)

// Recorder is the narrow audit contract this slice needs.
type Recorder interface {
	Record(ctx context.Context, event audit.Event)
}
