// Package docs embeds the operator documents the CLI can print without the
// repository on disk.
package docs

import _ "embed"

// UpgradeNotes is docs/UPGRADE.md, printed by `bajet upgrade-notes`.
//
//go:embed UPGRADE.md
var UpgradeNotes string
