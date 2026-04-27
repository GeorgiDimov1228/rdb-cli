#!/bin/bash
# Package the rdb binary as a .deb.
# Usage: ./scripts/package.sh [VERSION] [ARCH] [BINARY_PATH]
#   VERSION:     0.1.0-1                (default: derived from git tag)
#   ARCH:        amd64 | arm64          (default: amd64)
#   BINARY_PATH: path to compiled rdb   (default: ./rdb)
set -euo pipefail

cd "$(dirname "$0")/.."

# Default VERSION from latest git tag (vX.Y.Z-N -> X.Y.Z-N).
if [ -n "${1:-}" ]; then
    VERSION="$1"
else
    GIT_TAG="$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.1.0-1")"
    VERSION="${GIT_TAG#v}"
fi

ARCH="${2:-amd64}"
BINARY_PATH="${3:-./rdb}"

PACKAGE_NAME="rdb-cli"
DESCRIPTION="Radibase command-line tool for managing 402+ cloud resource types"

if [ ! -x "${BINARY_PATH}" ]; then
    echo "Error: binary not found or not executable: ${BINARY_PATH}" >&2
    echo "Run ./scripts/build.sh first." >&2
    exit 1
fi

PKG_DIR="${PACKAGE_NAME}_${VERSION}_${ARCH}"
echo "Building ${PKG_DIR}.deb"

rm -rf "${PKG_DIR}"
mkdir -p "${PKG_DIR}/DEBIAN"
mkdir -p "${PKG_DIR}/usr/bin"

install -m 0755 "${BINARY_PATH}" "${PKG_DIR}/usr/bin/rdb"

# Render control file.
sed \
    -e "s|\${PACKAGE_NAME}|${PACKAGE_NAME}|g" \
    -e "s|\${VERSION}|${VERSION}|g" \
    -e "s|\${ARCH}|${ARCH}|g" \
    -e "s|\${DESCRIPTION}|${DESCRIPTION}|g" \
    debian/control.template > "${PKG_DIR}/DEBIAN/control"

# Maintainer scripts.
install -m 0755 debian/postinst "${PKG_DIR}/DEBIAN/postinst"
install -m 0755 debian/prerm    "${PKG_DIR}/DEBIAN/prerm"

# Build the .deb.
# -Zxz: force xz compression for control.tar and data.tar.
#   Aptly does NOT support zstd (which is dpkg-deb's default on Debian 12+).
#   Pinning xz keeps the .deb consumable by both modern apt-get and aptly's
#   internal indexer (which still uses an older deb parser).
dpkg-deb --build --root-owner-group -Zxz "${PKG_DIR}"

OUTPUT="${PKG_DIR}.deb"
rm -rf "${PKG_DIR}"

echo "Package created: ${OUTPUT}"
ls -la "${OUTPUT}"
