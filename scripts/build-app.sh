#!/usr/bin/env bash
# Build the application binary. The module path, the binary name and the
# ldflags target all come from scripts/chassis.env, so this script is identical
# in both repositories.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
# shellcheck source=scripts/chassis.env
. scripts/chassis.env

version="$(git rev-parse --short HEAD 2>/dev/null || echo dev)"

mkdir -p build
go build -trimpath \
  -ldflags "-X ${CHASSIS_MODULE}/internal/bootstrap.buildVersion=${version}" \
  -o "./build/${CHASSIS_SLUG}" \
  "./cmd/${CHASSIS_SLUG}"
