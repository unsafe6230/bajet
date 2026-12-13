package backup

// DTOs carried by the backup manifest, status endpoint, and CLI output.

// Counts is the row summary a manifest carries. It is read from the vacuumed
// snapshot, not the live database, so it describes exactly what was packed.
type Counts struct {
	Transactions int64 `json:"transactions"`
	Accounts     int64 `json:"accounts"`
	Categories   int64 `json:"categories"`
	Imports      int64 `json:"imports"`
	Attachments  int64 `json:"attachments"`
}

// Entry pins one file inside the archive.
type Entry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is the archive index. It never contains an absolute path.
type Manifest struct {
	FormatVersion    int     `json:"format_version"`
	SchemaVersion    int64   `json:"schema_version"`
	AppVersion       string  `json:"app_version"`
	CreatedAt        string  `json:"created_at"`
	ChecksumsSHA256  string  `json:"checksums_sha256"`
	Counts           Counts  `json:"counts"`
	Entries          []Entry `json:"entries"`
	ManifestChecksum string  `json:"manifest_checksum,omitempty"`
}

// File describes one backup on disk.
type File struct {
	Filename  string `json:"filename"`
	SizeBytes int64  `json:"size_bytes"`
	CreatedAt string `json:"created_at"`
}

// Status is what the settings screen polls.
type Status struct {
	DatabaseBytes   int64  `json:"database_bytes"`
	AttachmentCount int64  `json:"attachment_count"`
	AttachmentBytes int64  `json:"attachment_bytes"`
	SchemaVersion   int64  `json:"schema_version"`
	Running         bool   `json:"running"`
	LastBackupAt    string `json:"last_backup_at"`
	Backups         []File `json:"backups"`
}

// Actor carries the audit identity of a backup started from HTTP.
type Actor struct {
	UserID    *int64
	BudgetID  *int64
	IP        string
	UserAgent string
}
