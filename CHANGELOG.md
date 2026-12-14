# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - 2026-12-14

### Added
- Initial open-source Go desktop app scaffold for `pk-computer-utility`.
- Cross-platform system monitoring (CPU, per-core CPU, RAM, swap, disk usage, host uptime/OS info).
- OS-specific temperature reading support:
  - macOS (Darwin) temperature/thermal fallback implementation.
  - Linux/Windows sensor-based implementation.
- Concurrent scanning modules:
  - Junk/cache scanner across macOS, Windows, Linux.
  - Expanded cache/temp coverage (including macOS `~/Library/Caches`, `~/Library/Logs`, `~/.Trash`, `~/.npm`, CoreSimulator caches, `/Library/Caches`, `/Library/Logs`).
  - Large files scanner with configurable threshold (default 250MB).
  - Duplicate file scanner with size-group + partial-hash + full-hash pipeline.
- Safe cleaner service with protected-path guardrails and explicit confirmation checks.
- Fyne v2 tabbed desktop UI with System Monitor, Junk Cleaner, Large Files, and Duplicate Finder tabs.
- Live UI updates every 2 seconds using `fyne.Do`.
- Cross-OS build scripts:
  - `scripts/build-macos.sh`
  - `scripts/build-linux.sh`
  - `scripts/build-windows.sh`
  - `scripts/run-macos.sh` for launching `.app` without terminal-attached binary execution.
- Project metadata and docs:
  - MIT [LICENSE](./LICENSE)
  - [README.md](./README.md)
  - [.gitignore](./.gitignore)
