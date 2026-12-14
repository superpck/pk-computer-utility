#!/usr/bin/env bash

# Exit immediately on error, undefined variable, or failed pipeline command.
set -euo pipefail

# Move to repository root (one level above this scripts directory).
cd "$(dirname "$0")/.."

# Ensure output directory exists for build artifacts.
rm -rf dist
mkdir -p dist

# Resolve module dependencies and keep go.mod/go.sum consistent.
go mod tidy

# Install Fyne CLI if it is not already available in PATH.
if ! command -v fyne >/dev/null 2>&1; then
  # Install Fyne packaging tool into GOPATH/bin.
  go install fyne.io/tools/cmd/fyne@latest
fi

# Add GOPATH/bin to PATH so the installed `fyne` command is discoverable.
export PATH="$(go env GOPATH)/bin:$PATH"

# Build macOS binary for Apple Silicon (arm64) for CLI/manual execution.
GOOS=darwin GOARCH=arm64 go build -o dist/pk-computer-utility-darwin-arm64 .

# Build macOS binary for Intel (amd64) for CLI/manual execution.
GOOS=darwin GOARCH=amd64 go build -o dist/pk-computer-utility-darwin-amd64 .

# Build native macOS GUI app bundle (.app) to avoid terminal window usage.
fyne package --os darwin --name pk-computer-utility --appID com.superpck.pk-computer-utility

# Move generated .app bundle into dist folder.
mv -f pk-computer-utility.app dist/pk-computer-utility.app

# Print output summary including binaries and app bundle.
ls -lh dist/pk-computer-utility-darwin-*
ls -ld dist/pk-computer-utility.app
