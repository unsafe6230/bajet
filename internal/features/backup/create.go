package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bajet/db/migrations"
	"bajet/internal/features/audit"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/database"
)

const fileMode = 0o640

func (s *Service) writeTarget(ctx context.Context, target string, actor Actor) (File, error) {
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return File{}, fmt.Errorf("backup: buat direktori: %w", err)
	}
	created := s.now().UTC()
	temp, err := os.CreateTemp(filepath.Dir(target), ".bajet-backup-*.tar.gz")
	if err != nil {
		return File{}, fmt.Errorf("backup: buat berkas sementara: %w", err)
	}
	tempName := temp.Name()
	defer func() { _ = os.Remove(tempName) }()
	manifest, err := s.writeArchive(ctx, temp, created)
	if err != nil {
		_ = temp.Close()
		return File{}, err
	}
	if err := temp.Close(); err != nil {
		return File{}, fmt.Errorf("backup: tutup arsip: %w", err)
	}
	if err := os.Rename(tempName, target); err != nil {
		return File{}, fmt.Errorf("backup: pasang arsip: %w", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		return File{}, fmt.Errorf("backup: baca arsip: %w", err)
	}
	s.record(ctx, actor, filepath.Base(target), manifest, info.Size())
	return File{
		Filename:  filepath.Base(target),
		SizeBytes: info.Size(),
		CreatedAt: manifest.CreatedAt,
	}, nil
}

func (s *Service) outputPath(out string) (string, error) {
	if strings.TrimSpace(out) == "" {
		out = s.backupsDir
	}
	if out == "" {
		out = filepath.Join(s.dataDir, "backups")
	}
	if strings.HasSuffix(out, ".tar.gz") {
		return out, nil
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		return "", fmt.Errorf("backup: buat direktori: %w", err)
	}
	return filepath.Join(out, s.filename(s.now().UTC())), nil
}

func (s *Service) filename(created time.Time) string {
	return "bajet-backup-" + created.Format(backupLayout) + ".tar.gz"
}

func (s *Service) writeArchive(
	ctx context.Context,
	out io.Writer,
	created time.Time,
) (Manifest, error) {
	snapshot, err := s.vacuum(ctx)
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = os.Remove(snapshot) }()

	manifest, err := s.manifest(ctx, snapshot, created)
	if err != nil {
		return Manifest{}, err
	}
	gzipWriter := gzip.NewWriter(out)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := writeFileEntry(tarWriter, databaseEntry, snapshot); err != nil {
		return Manifest{}, err
	}
	for _, entry := range manifest.Entries {
		if entry.Path == databaseEntry {
			continue
		}
		if err := writeFileEntry(
			tarWriter,
			entry.Path,
			filepath.Join(s.dataDir, entry.Path),
		); err != nil {
			return Manifest{}, err
		}
	}
	if err := writeManifest(tarWriter, manifest); err != nil {
		return Manifest{}, err
	}
	if err := tarWriter.Close(); err != nil {
		return Manifest{}, fmt.Errorf("backup: tutup tar: %w", err)
	}
	if err := gzipWriter.Close(); err != nil {
		return Manifest{}, fmt.Errorf("backup: tutup gzip: %w", err)
	}
	return manifest, nil
}

func (s *Service) vacuum(ctx context.Context) (string, error) {
	dir, err := os.MkdirTemp("", "bajet-vacuum-")
	if err != nil {
		return "", fmt.Errorf("backup: direktori sementara: %w", err)
	}
	path := filepath.Join(dir, databaseEntry)
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("backup: VACUUM INTO: %w", err)
	}
	return path, nil
}

func (s *Service) manifest(
	ctx context.Context,
	snapshot string,
	created time.Time,
) (Manifest, error) {
	schemaVersion, err := migrations.LatestVersion()
	if err != nil {
		return Manifest{}, err
	}
	checksums, err := migrations.ChecksumsSHA256()
	if err != nil {
		return Manifest{}, err
	}
	counts, err := s.countSnapshot(ctx, snapshot)
	if err != nil {
		return Manifest{}, err
	}
	entries, err := s.entries(snapshot)
	if err != nil {
		return Manifest{}, err
	}
	counts.Attachments = int64(len(entries) - 1)
	return Manifest{
		FormatVersion:   FormatVersion,
		SchemaVersion:   schemaVersion,
		AppVersion:      s.version,
		CreatedAt:       sqltime.Format(created),
		ChecksumsSHA256: checksums,
		Counts:          counts,
		Entries:         entries,
	}, nil
}

func (s *Service) countSnapshot(ctx context.Context, path string) (Counts, error) {
	db, err := database.Open(database.DSN(path))
	if err != nil {
		return Counts{}, fmt.Errorf("backup: buka snapshot: %w", err)
	}
	defer func() { _ = db.Close() }()
	return NewSQLRepository(db.DB).Counts(ctx)
}

func (s *Service) entries(snapshot string) ([]Entry, error) {
	dbEntry, err := describe(databaseEntry, snapshot)
	if err != nil {
		return nil, err
	}
	attachments, err := s.attachmentEntries()
	if err != nil {
		return nil, err
	}
	entries := append([]Entry{dbEntry}, attachments...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, nil
}

func (s *Service) attachmentEntries() ([]Entry, error) {
	root := filepath.Join(s.dataDir, "attachments")
	entries := make([]Entry, 0)
	err := filepath.WalkDir(root, func(path string, item os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if item.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(s.dataDir, path)
		if err != nil {
			return err
		}
		entry, err := describe(filepath.ToSlash(relative), path)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("backup: baca lampiran: %w", err)
	}
	return entries, nil
}

func describe(archivePath, path string) (Entry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Entry{}, fmt.Errorf("backup: baca entri: %w", err)
	}
	sum, err := hashFile(path)
	if err != nil {
		return Entry{}, err
	}
	return Entry{Path: archivePath, Size: info.Size(), SHA256: sum}, nil
}

func hashFile(path string) (string, error) {
	handle, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("backup: buka entri: %w", err)
	}
	defer func() { _ = handle.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, handle); err != nil {
		return "", fmt.Errorf("backup: hash entri: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func writeFileEntry(writer *tar.Writer, name, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("backup: stat %s: %w", name, err)
	}
	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return fmt.Errorf("backup: header %s: %w", name, err)
	}
	header.Name = name
	header.Uid, header.Gid = 0, 0
	header.Uname, header.Gname = "", ""
	if err := writer.WriteHeader(header); err != nil {
		return fmt.Errorf("backup: tulis header %s: %w", name, err)
	}
	handle, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("backup: buka %s: %w", name, err)
	}
	defer func() { _ = handle.Close() }()
	if _, err := io.Copy(writer, handle); err != nil {
		return fmt.Errorf("backup: tulis %s: %w", name, err)
	}
	return nil
}

func writeManifest(writer *tar.Writer, manifest Manifest) error {
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("backup: encode manifest: %w", err)
	}
	header := &tar.Header{
		Name: manifestEntry,
		Mode: fileMode,
		Size: int64(len(encoded)),
	}
	if err := writer.WriteHeader(header); err != nil {
		return fmt.Errorf("backup: tulis manifest: %w", err)
	}
	if _, err := writer.Write(encoded); err != nil {
		return fmt.Errorf("backup: tulis manifest: %w", err)
	}
	return nil
}

func (s *Service) record(
	ctx context.Context,
	actor Actor,
	filename string,
	manifest Manifest,
	size int64,
) {
	if s.recorder == nil {
		return
	}
	s.recorder.Record(ctx, audit.Event{
		Action:      audit.ActionBackupCreated,
		Target:      filename,
		BudgetID:    actor.BudgetID,
		ActorUserID: actor.UserID,
		IP:          actor.IP,
		UserAgent:   actor.UserAgent,
		CreatedAt:   s.now().UTC(),
		Detail: map[string]any{
			"size_bytes":   size,
			"schema":       manifest.SchemaVersion,
			"transactions": manifest.Counts.Transactions,
		},
	})
}
