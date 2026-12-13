package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bajet/db/migrations"
)

// RestoreOptions names the archive and destination. Force allows replacing a
// directory that already holds data.
type RestoreOptions struct {
	From    string
	DataDir string
	Force   bool
}

// Restore verifies every byte in a staging directory, then swaps the whole
// directory into place. A failed verification leaves the destination untouched.
func (s *Service) Restore(ctx context.Context, options RestoreOptions) (Manifest, error) {
	_ = ctx
	target := filepath.Clean(options.DataDir)
	if target == "" || target == "." || target == string(os.PathSeparator) {
		return Manifest{}, fmt.Errorf("backup: direktori tujuan tidak valid")
	}
	if !options.Force {
		occupied, err := hasData(target)
		if err != nil {
			return Manifest{}, err
		}
		if occupied {
			return Manifest{}, ErrTargetNotEmpty
		}
	}
	staging := target + ".tmp"
	if err := os.RemoveAll(staging); err != nil {
		return Manifest{}, fmt.Errorf("backup: bersihkan staging: %w", err)
	}
	if err := os.MkdirAll(staging, 0o750); err != nil {
		return Manifest{}, fmt.Errorf("backup: buat staging: %w", err)
	}
	manifest, err := extractAndVerify(options.From, staging)
	if err != nil {
		_ = os.RemoveAll(staging)
		return Manifest{}, err
	}
	if err := checkSchema(manifest.SchemaVersion); err != nil {
		_ = os.RemoveAll(staging)
		return Manifest{}, err
	}
	if err := s.install(target, staging); err != nil {
		_ = os.RemoveAll(staging)
		return Manifest{}, err
	}
	return manifest, nil
}

func hasData(target string) (bool, error) {
	info, err := os.Stat(target)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("backup: baca tujuan: %w", err)
	}
	if !info.IsDir() {
		return true, nil
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return false, fmt.Errorf("backup: baca tujuan: %w", err)
	}
	return len(entries) > 0, nil
}

func checkSchema(archiveVersion int64) error {
	latest, err := migrations.LatestVersion()
	if err != nil {
		return err
	}
	if archiveVersion > latest {
		return ErrSchemaNewer
	}
	return nil
}

func (s *Service) install(target, staging string) error {
	old := ""
	if _, err := os.Stat(target); err == nil {
		old = target + ".old-" + s.now().UTC().Format("20060102-150405.000000000")
		if err := os.Rename(target, old); err != nil {
			return fmt.Errorf("backup: geser tujuan lama: %w", err)
		}
	}
	if err := os.Rename(staging, target); err != nil {
		if old != "" {
			_ = os.Rename(old, target)
		}
		return fmt.Errorf("backup: pasang tujuan: %w", err)
	}
	if old != "" {
		_ = os.RemoveAll(old)
	}
	return nil
}

func extractAndVerify(archive, staging string) (Manifest, error) {
	handle, err := os.Open(archive)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: buka arsip: %w", err)
	}
	defer func() { _ = handle.Close() }()
	gzipReader, err := gzip.NewReader(handle)
	if err != nil {
		return Manifest{}, ErrInvalidArchive
	}
	defer func() { _ = gzipReader.Close() }()
	tarReader := tar.NewReader(gzipReader)

	manifestBytes, seen, err := extractEntries(tarReader, staging)
	if err != nil {
		return Manifest{}, err
	}
	if len(manifestBytes) == 0 {
		return Manifest{}, ErrInvalidArchive
	}
	manifest := Manifest{}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return Manifest{}, ErrInvalidArchive
	}
	if manifest.FormatVersion > FormatVersion {
		return Manifest{}, ErrInvalidArchive
	}
	if err := verifyManifest(staging, manifest, seen); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

type archiveState struct {
	staging  string
	seen     map[string]bool
	manifest []byte
}

func extractEntries(reader *tar.Reader, staging string) ([]byte, map[string]bool, error) {
	state := archiveState{staging: staging, seen: make(map[string]bool)}
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return state.manifest, state.seen, nil
		}
		if err != nil {
			return nil, nil, ErrInvalidArchive
		}
		if err := state.add(header, reader); err != nil {
			return nil, nil, err
		}
	}
}

func (s *archiveState) add(header *tar.Header, reader *tar.Reader) error {
	name, ok := safeEntry(header.Name)
	if !ok {
		return ErrInvalidArchive
	}
	if header.Typeflag == tar.TypeDir {
		return os.MkdirAll(filepath.Join(s.staging, filepath.FromSlash(name)), 0o750)
	}
	if !header.FileInfo().Mode().IsRegular() {
		return ErrInvalidArchive
	}
	content, err := io.ReadAll(reader)
	if err != nil {
		return ErrInvalidArchive
	}
	if name == manifestEntry {
		s.manifest = content
		return nil
	}
	if s.seen[name] {
		return ErrInvalidArchive
	}
	s.seen[name] = true
	return writeStaged(s.staging, name, content)
}

func safeEntry(raw string) (string, bool) {
	if raw == "" || strings.Contains(raw, "\\") {
		return "", false
	}
	clean := path.Clean(raw)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return "", false
	}
	if clean == databaseEntry || clean == manifestEntry {
		return clean, true
	}
	if strings.HasPrefix(clean, "attachments/") {
		return clean, true
	}
	return "", false
}

func writeStaged(staging, name string, content []byte) error {
	dest := filepath.Join(staging, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return fmt.Errorf("backup: buat direktori entri: %w", err)
	}
	if err := os.WriteFile(dest, content, fileMode); err != nil {
		return fmt.Errorf("backup: tulis entri: %w", err)
	}
	return nil
}

func verifyManifest(staging string, manifest Manifest, seen map[string]bool) error {
	listed := make(map[string]bool, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		if listed[entry.Path] {
			return ErrManifestMismatch
		}
		listed[entry.Path] = true
		if !seen[entry.Path] {
			return ErrManifestMismatch
		}
		actual, err := describeStaged(staging, entry.Path)
		if err != nil {
			return err
		}
		if actual.SHA256 != entry.SHA256 || actual.Size != entry.Size {
			return ErrManifestMismatch
		}
	}
	for name := range seen {
		if !listed[name] {
			return ErrManifestMismatch
		}
	}
	if !listed[databaseEntry] {
		return ErrManifestMismatch
	}
	return nil
}

func describeStaged(staging, name string) (Entry, error) {
	file := filepath.Join(staging, filepath.FromSlash(name))
	info, err := os.Stat(file)
	if err != nil {
		return Entry{}, ErrManifestMismatch
	}
	handle, err := os.Open(file)
	if err != nil {
		return Entry{}, fmt.Errorf("backup: buka entri: %w", err)
	}
	defer func() { _ = handle.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, handle); err != nil {
		return Entry{}, fmt.Errorf("backup: hash entri: %w", err)
	}
	return Entry{
		Path:   name,
		Size:   info.Size(),
		SHA256: hex.EncodeToString(digest.Sum(nil)),
	}, nil
}

// Status reads live sizes and the backup directory. It never starts a job.
func (s *Service) Status() (Status, error) {
	status := Status{SchemaVersion: currentSchema()}
	if info, err := os.Stat(s.dbPath); err == nil {
		status.DatabaseBytes = info.Size()
	}
	count, bytes, err := attachmentUsage(filepath.Join(s.dataDir, "attachments"))
	if err != nil {
		return Status{}, err
	}
	status.AttachmentCount = count
	status.AttachmentBytes = bytes
	files, err := s.List()
	if err != nil {
		return Status{}, err
	}
	status.Backups = files
	status.Running = s.Running()
	if len(files) > 0 {
		status.LastBackupAt = files[0].CreatedAt
	}
	return status, nil
}

func currentSchema() int64 {
	version, err := migrations.LatestVersion()
	if err != nil {
		return 0
	}
	return version
}

func attachmentUsage(root string) (int64, int64, error) {
	var count, bytes int64
	err := filepath.WalkDir(root, func(_ string, item os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if item.IsDir() {
			return nil
		}
		info, err := item.Info()
		if err != nil {
			return err
		}
		count++
		bytes += info.Size()
		return nil
	})
	if err != nil {
		return 0, 0, fmt.Errorf("backup: baca lampiran: %w", err)
	}
	return count, bytes, nil
}

// List returns backups newest first.
func (s *Service) List() ([]File, error) {
	entries, err := os.ReadDir(s.backupsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []File{}, nil
		}
		return nil, fmt.Errorf("backup: baca direktori: %w", err)
	}
	files := make([]File, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !backupName.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("backup: baca berkas: %w", err)
		}
		files = append(files, File{
			Filename:  entry.Name(),
			SizeBytes: info.Size(),
			CreatedAt: createdFromName(entry.Name(), info.ModTime()),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Filename > files[j].Filename })
	return files, nil
}

func createdFromName(name string, fallback time.Time) string {
	raw := strings.TrimSuffix(strings.TrimPrefix(name, "bajet-backup-"), ".tar.gz")
	parsed, err := time.ParseInLocation(backupLayout, raw, time.UTC)
	if err != nil {
		return fallback.UTC().Format(time.RFC3339)
	}
	return parsed.UTC().Format(time.RFC3339)
}

// Prune keeps the newest n backups and returns the deleted filenames.
func (s *Service) Prune(keep int) ([]File, error) {
	if keep <= 0 {
		keep = 5
	}
	files, err := s.List()
	if err != nil {
		return nil, err
	}
	if len(files) <= keep {
		return []File{}, nil
	}
	removed := make([]File, 0, len(files)-keep)
	for _, file := range files[keep:] {
		if err := s.Delete(file.Filename); err != nil {
			return nil, err
		}
		removed = append(removed, file)
	}
	return removed, nil
}

func (s *Service) Delete(name string) error {
	path, err := s.Path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return fmt.Errorf("backup: hapus berkas: %w", err)
	}
	return nil
}

// Path resolves a downloadable backup name. Pattern matching happens before
// any path join so traversal never reaches the filesystem.
func (s *Service) Path(name string) (string, error) {
	if !backupName.MatchString(name) || filepath.Base(name) != name {
		return "", ErrInvalidFilename
	}
	path := filepath.Join(s.backupsDir, name)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("backup: baca berkas: %w", err)
	}
	return path, nil
}
