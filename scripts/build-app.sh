#!/usr/bin/env bash
# Build the application binary. The module path, the binary name and the
# ldflags target all come from scripts/chassis.env, so this script is identical
# in both repositories.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
# shellcheck source=scripts/chassis.env
. scripts/chassis.env

version="$(tr -d '[:space:]' < VERSION 2>/dev/null || true)"
version="${version:-dev}"
commit="$(git rev-parse --short HEAD 2>/dev/null || echo dev)"
if [[ -n "${SOURCE_DATE_EPOCH:-}" ]]; then
  build_date="$(date -u -d "@${SOURCE_DATE_EPOCH}" +%Y-%m-%dT%H:%M:%SZ)"
else
  build_date="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
fi

mkdir -p build
go build -trimpath \
  -ldflags "-X main.version=${version} -X main.commit=${commit} -X main.buildDate=${build_date}" \
  -o "./build/${CHASSIS_SLUG}" \
  "./cmd/${CHASSIS_SLUG}"
