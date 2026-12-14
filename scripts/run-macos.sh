#!/usr/bin/env bash

# Exit immediately on error, undefined variable, or failed pipeline command.
set -euo pipefail

# Move to repository root (one level above this scripts directory).
cd "$(dirname "$0")/.."

# Build macOS artifacts (including GUI .app bundle) before launching.
bash scripts/build-macos.sh

# Launch the GUI .app bundle detached from terminal to avoid extra terminal window usage.
open dist/pk-computer-utility.app
