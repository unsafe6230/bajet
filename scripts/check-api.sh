#!/usr/bin/env bash
# api/openapi.yaml must parse and validate before it becomes a client contract.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

go run ./cmd/apicheck
printf 'openapi contract is valid\n'
