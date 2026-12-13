#!/usr/bin/env bash
# Migration seal gate (PILLARS.md §5, docs/UPGRADE.md).
#
# Fails when a sealed migration changed, a checksum has no file, a migration on
# disk has no checksum, or the append-only rows are not in increasing order.
# `-check` never writes, so a failing gate cannot launder the violation.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

exec go run ./cmd/seal -check
