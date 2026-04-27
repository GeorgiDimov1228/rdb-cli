#!/bin/bash
# Build the rdb binary for a target architecture.
# Usage: ./scripts/build.sh [GOOS] [GOARCH] [OUTPUT_NAME]
#   GOOS:        linux | darwin   (default: linux)
#   GOARCH:      amd64 | arm64    (default: amd64)
#   OUTPUT_NAME: binary path      (default: rdb)
set -euo pipefail

GOOS="${1:-linux}"
GOARCH="${2:-amd64}"
OUTPUT_NAME="${3:-rdb}"

cd "$(dirname "$0")/.."

# Resolve version from git, fall back to 0.0.0-dev for shallow checkouts.
if VERSION="$(git describe --tags --always --dirty 2>/dev/null)"; then :;
else VERSION="0.0.0-dev"; fi
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

LDFLAGS="-s -w \
  -X 'main.version=${VERSION}' \
  -X 'main.commit=${COMMIT}' \
  -X 'main.buildDate=${DATE}'"

echo "Building rdb (${GOOS}/${GOARCH}) version=${VERSION} commit=${COMMIT}"

CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags "${LDFLAGS}" -o "${OUTPUT_NAME}" .

ls -la "${OUTPUT_NAME}"
