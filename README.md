# pk-computer-utility

Open-source, multi-OS desktop utility app using pure Go + Fyne v2:

- Computer status monitoring (CPU, RAM, swap, disk, host info, temperature)
- Space usage checks (large files, duplicate files)
- Safe cleanup (junk scan + delete flow)
- Junk scan covers OS/dev cache paths per platform, temp folders with age filtering, old installers, stale `node_modules`, and stale `.angular/cache`
- UI includes Dark/Light theme toggle, scan cancel actions, and selectable clean with Trash or permanent delete

## Structure

- `internal/models/types.go` shared API/data types
- `internal/monitor/` system metrics + temperature readers (build-tagged per OS)
- `internal/scanner/` concurrent scanners (junk, large files, duplicates)
- `internal/cleaner/` safe delete service with protected-path guardrails
- `internal/ui/app_ui.go` Fyne tabbed desktop interface
- `main.go` app entrypoint and monitor background loop

## Dependencies

- `fyne.io/fyne/v2`
- `github.com/shirou/gopsutil/v4`
- `github.com/cespare/xxhash/v2`

## Quick Validate

```bash
go mod tidy
go build -o pk-computer-utility .
```

## Build Scripts (per OS)

```bash
# macOS (arm64 + amd64 binaries + .app bundle)
bash scripts/build-macos.sh

# Linux (arm64 + amd64)
bash scripts/build-linux.sh

# Windows (arm64 + amd64)
bash scripts/build-windows.sh

# macOS launch without terminal-attached binary window
bash scripts/run-macos.sh
```

Artifacts are created in `dist/`.  
For macOS, run `dist/pk-computer-utility.app` (or use `scripts/run-macos.sh`) to avoid terminal-attached execution.

## License

MIT
