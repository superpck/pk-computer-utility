#!/usr/bin/env bash

# Exit immediately on error, undefined variable, or failed pipeline command.
set -euo pipefail

# Move to repository root (one level above this scripts directory).
cd "$(dirname "$0")/.."

# Ensure output directory exists for build artifacts.
mkdir -p dist

# Resolve module dependencies and keep go.mod/go.sum consistent.
go mod tidy

# Build Linux binary for x86_64.
GOOS=linux GOARCH=amd64 go build -o dist/pk-computer-utility-linux-amd64 .

# Build Linux binary for ARM64.
GOOS=linux GOARCH=arm64 go build -o dist/pk-computer-utility-linux-arm64 .

# Print output summary.
ls -lh dist/pk-computer-utility-linux-*
