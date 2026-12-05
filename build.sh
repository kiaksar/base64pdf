#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
mkdir -p dist

echo "Building Windows (Intel / x86_64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/base64pdf-windows-intel.exe .

echo "Building macOS (Intel / x86_64)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o dist/base64pdf-mac-amd64 .

echo "Building macOS (Apple Silicon / arm64)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/base64pdf-mac-arm64 .

echo "Creating macOS Universal binary..."
lipo -create -output dist/base64pdf-mac dist/base64pdf-mac-amd64 dist/base64pdf-mac-arm64
rm -f dist/base64pdf-mac-amd64 dist/base64pdf-mac-arm64
chmod +x dist/base64pdf-mac

echo "Done! Distributables in dist/:"
ls -lh dist/
