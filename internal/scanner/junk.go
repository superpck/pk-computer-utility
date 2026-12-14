package scanner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"pk-computer-utility/internal/models"
)

var installerExts = map[string]struct{}{
	".dmg":      {},
	".pkg":      {},
	".exe":      {},
	".msi":      {},
	".deb":      {},
	".appimage": {},
}

func ScanJunk(ctx context.Context, workers int, onProgress func(int64)) ([]models.JunkItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	roots := junkScanRoots(home)

	junk := make([]models.FileItem, 0, 256)
	var mu sync.Mutex
	appendJunk := func(item models.FileItem) {
		mu.Lock()
		junk = append(junk, item)
		mu.Unlock()
	}

	if err := WalkFiles(ctx, WalkOptions{
		Roots:         roots,
		Workers:       workers,
		ProgressEvery: 200,
		OnProgress:    onProgress,
		OnFile: func(item models.FileItem) error {
			appendJunk(item)
			return nil
		},
	}); err != nil {
		return nil, err
	}

	downloads := filepath.Join(home, "Downloads")
	if err := WalkFiles(ctx, WalkOptions{
		Roots:         []string{downloads},
		Workers:       workers,
		ProgressEvery: 100,
		OnProgress:    onProgress,
		OnFile: func(item models.FileItem) error {
			ext := strings.ToLower(filepath.Ext(item.Path))
			if _, ok := installerExts[ext]; !ok {
				return nil
			}
			if isOlderThan(item.ModifiedAt, 14) {
				appendJunk(item)
			}
			return nil
		},
	}); err != nil {
		return nil, err
	}

	err = filepath.WalkDir(home, func(path string, d os.DirEntry, walkErr error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if walkErr != nil {
			return nil
		}
		if d == nil || !d.IsDir() {
			return nil
		}
		if d.Name() == "node_modules" {
			info, err := d.Info()
			if err == nil && isOlderThan(info.ModTime(), 30) {
				appendJunk(models.FileItem{
					Path:       path,
					Size:       0,
					ModifiedAt: info.ModTime(),
					IsDir:      true,
				})
			}
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil && err != context.Canceled {
		return nil, err
	}

	sort.Slice(junk, func(i, j int) bool {
		return junk[i].Size > junk[j].Size
	})
	return junk, nil
}

func junkScanRoots(home string) []string {
	roots := []string{os.TempDir()}
	switch runtime.GOOS {
	case "darwin":
		roots = append(roots,
			filepath.Join(home, "Library", "Caches"),
			filepath.Join(home, "Library", "Logs"),
			filepath.Join(home, ".Trash"),
			filepath.Join(home, ".npm"),
			filepath.Join(home, "Library", "Developer", "CoreSimulator", "Caches"),
			filepath.Join(home, "Library", "Developer", "Xcode", "DerivedData"),
			filepath.Join(home, "Library", "Developer", "Xcode", "iOS DeviceSupport"),
			filepath.Join(home, "Library", "Application Support", "Code", "Cache"),
			filepath.Join(home, "Library", "Application Support", "Code", "CachedData"),
			filepath.Join("/", "Library", "Caches"),
			filepath.Join("/", "Library", "Logs"),
			filepath.Join("/", "private", "var", "tmp"),
		)
	case "windows":
		roots = append(roots,
			filepath.Join(home, "AppData", "Local", "Temp"),
			filepath.Join(home, "AppData", "Local", "Microsoft", "Windows", "INetCache"),
			filepath.Join(home, "AppData", "Local", "CrashDumps"),
			filepath.Join(home, ".npm"),
		)
	default:
		roots = append(roots,
			filepath.Join("/", "tmp"),
			filepath.Join("/", "var", "tmp"),
			filepath.Join(home, ".cache"),
			filepath.Join(home, ".npm"),
			filepath.Join(home, ".local", "share", "Trash", "files"),
		)
	}

	return uniqueExistingDirs(roots)
}

func uniqueExistingDirs(paths []string) []string {
	seen := make(map[string]struct{}, len(paths))
	roots := make([]string, 0, len(paths))
	for _, path := range paths {
		clean := filepath.Clean(path)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		info, err := os.Stat(clean)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
				continue
			}
			continue
		}
		if !info.IsDir() {
			continue
		}
		seen[clean] = struct{}{}
		roots = append(roots, clean)
	}
	return roots
}
