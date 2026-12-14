package scanner

import (
	"context"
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

	var roots []string
	roots = append(roots, os.TempDir())
	switch runtime.GOOS {
	case "darwin":
		roots = append(roots, filepath.Join(home, "Library", "Caches"), filepath.Join(home, ".npm"))
	case "windows":
		roots = append(roots, filepath.Join(home, "AppData", "Local", "Temp"), filepath.Join(home, ".npm"))
	default:
		roots = append(roots, "/tmp", filepath.Join(home, ".cache"), filepath.Join(home, ".npm"))
	}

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
