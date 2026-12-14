# pk-computer-utility

Open-source, multi-OS desktop utility backend (Go + Wails v2) for:

- Computer status monitoring (CPU, RAM, swap, disk, host info, temperature)
- Space usage checks (large files, duplicate files)
- Safe cleanup (junk scan + delete/trash flow)

## Backend Structure

- `internal/models/types.go` shared API/data types
- `internal/monitor/` system metrics + temperature readers (build-tagged per OS)
- `internal/scanner/` concurrent scanners (junk, large files, duplicates)
- `internal/cleaner/` safe delete service with protected-path guardrails
- `app.go` Wails-bound app methods + realtime `system:metrics`/`scan:progress` events

## Dependencies

- `github.com/shirou/gopsutil/v4`
- `github.com/cespare/xxhash/v2`
- `github.com/Bios-Marcel/wastebasket/v2`
- `github.com/wailsapp/wails/v2`

## Quick Validate

```bash
go mod tidy
go test ./...
```

## License

MIT
