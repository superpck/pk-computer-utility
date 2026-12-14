#!/usr/bin/env bash

# Exit immediately on error, undefined variable, or failed pipeline command.
set -euo pipefail

# Move to repository root (one level above this scripts directory).
cd "$(dirname "$0")/.."

# Ensure output directory exists for build artifacts.
mkdir -p dist

# Resolve module dependencies and keep go.mod/go.sum consistent.
go mod tidy

# Build macOS binary for Apple Silicon (arm64).
GOOS=darwin GOARCH=arm64 go build -o dist/pk-computer-utility-darwin-arm64 .

# Build macOS binary for Intel (amd64).
GOOS=darwin GOARCH=amd64 go build -o dist/pk-computer-utility-darwin-amd64 .

# Print output summary.
ls -lh dist/pk-computer-utility-darwin-*
