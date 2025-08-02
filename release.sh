#!/bin/bash

# RDB CLI Manual Release Script
set -e

VERSION=$(cat VERSION)
RELEASE_DIR="release-v${VERSION}"

echo "🚀 Creating release v${VERSION}"

# Clean any existing artifacts
echo "🧹 Cleaning previous builds..."
make clean

# Create release directory
echo "📁 Creating release directory: ${RELEASE_DIR}"
rm -rf "${RELEASE_DIR}"
mkdir -p "${RELEASE_DIR}"

# Build all platform binaries
echo "🔨 Building all platform binaries..."
make build-all

# Move binaries to release directory
echo "📦 Packaging binaries..."
mv rdb-* "${RELEASE_DIR}/"

# Create checksums
echo "🔐 Generating checksums..."
cd "${RELEASE_DIR}"
sha256sum * > checksums.txt
cd ..

# Create archive
echo "📚 Creating release archive..."
tar -czf "${RELEASE_DIR}.tar.gz" "${RELEASE_DIR}"

# Display release info
echo ""
echo "✅ Release v${VERSION} ready!"
echo "📁 Release directory: ${RELEASE_DIR}"
echo "📦 Release archive: ${RELEASE_DIR}.tar.gz"
echo ""
echo "📋 Binaries included:"
ls -la "${RELEASE_DIR}"/rdb-*
echo ""
echo "🔐 Checksums:"
cat "${RELEASE_DIR}/checksums.txt"
echo ""
echo "🚀 Next steps:"
echo "1. Test a binary: ./${RELEASE_DIR}/rdb-linux-amd64 version"
echo "2. Push to GitLab: git push origin filter"
echo "3. Create GitLab release manually at: https://git.radibase.com/devops/rdb-cli/-/releases/new"
echo "4. Upload ${RELEASE_DIR}.tar.gz or individual binaries"