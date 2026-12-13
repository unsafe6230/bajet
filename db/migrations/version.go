package migrations

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
)

// LatestVersion is the highest migration version in the embedded filesystem.
// Backup manifests use it to refuse restoring a database written by a newer
// binary.
func LatestVersion() (int64, error) {
	entries, err := readChecksums(Files)
	if err != nil {
		return 0, err
	}
	if len(entries) == 0 {
		return 0, fmt.Errorf("no migrations are sealed")
	}
	version, _, err := parseMigrationName(entries[len(entries)-1].name)
	if err != nil {
		return 0, err
	}
	return version, nil
}

// ChecksumsSHA256 identifies the sealed migration set a backup was taken with.
func ChecksumsSHA256() (string, error) {
	raw, err := fs.ReadFile(Files, ChecksumFile)
	if err != nil {
		return "", fmt.Errorf("read checksums: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
