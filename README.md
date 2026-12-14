# pk-computer-utility

Open-source, multi-OS desktop utility app using pure Go + Fyne v2:

- Computer status monitoring (CPU, RAM, swap, disk, host info, temperature)
- Space usage checks (large files, duplicate files)
- Safe cleanup (junk scan + delete flow)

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
# macOS (arm64 + amd64)
bash scripts/build-macos.sh

# Linux (arm64 + amd64)
bash scripts/build-linux.sh

# Windows (arm64 + amd64)
bash scripts/build-windows.sh
```

Artifacts are created in `dist/`.

## License

MIT
