package scanner

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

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

type junkTarget struct {
	category     string
	roots        []string
	olderThan    int
	topLevelOnly bool
}

func ScanJunk(ctx context.Context, workers int, onProgress func(int64)) ([]models.JunkItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	items := make([]models.JunkItem, 0, 512)
	var mu sync.Mutex
	appendItem := func(item models.JunkItem) {
		mu.Lock()
		items = append(items, item)
		mu.Unlock()
	}

	for _, target := range buildJunkTargets(home) {
		roots := existingDirs(target.roots)
		if len(roots) == 0 {
			continue
		}

		var skipRoot map[string]int
		if target.topLevelOnly {
			skipRoot = make(map[string]int, len(roots))
			for _, root := range roots {
				skipRoot[root] = pathDepth(root)
			}
		}

		err := WalkFiles(ctx, WalkOptions{
			Roots:         roots,
			Workers:       workers,
			ProgressEvery: 200,
			OnProgress:    onProgress,
			SkipDir: func(path string, _ fs.DirEntry) bool {
				if len(skipRoot) == 0 {
					return false
				}
				for root, depth := range skipRoot {
					if !strings.HasPrefix(path, root) {
						continue
					}
					if pathDepth(path) > depth+1 {
						return true
					}
				}
				return false
			},
			OnFile: func(file models.FileItem) error {
				if target.olderThan > 0 && !isOlderThan(file.ModifiedAt, target.olderThan) {
					return nil
				}
				appendItem(models.JunkItem{
					Category:     target.category,
					Path:         file.Path,
					Size:         file.Size,
					LastModified: file.ModifiedAt,
				})
				return nil
			},
		})
		if err != nil {
			return nil, err
		}
	}

	if err := scanOldInstallers(ctx, home, workers, onProgress, appendItem); err != nil {
		return nil, err
	}

	if err := scanStaleWorkspaceDirs(ctx, home, appendItem); err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Size > items[j].Size
	})
	return items, nil
}

func buildJunkTargets(home string) []junkTarget {
	switch runtime.GOOS {
	case "darwin":
		cacheSubdirs := topLevelSubdirs(filepath.Join(home, "Library", "Caches"))
		return []junkTarget{
			{category: "System Temp", roots: []string{os.TempDir()}, olderThan: 3},
			{category: "App Caches", roots: cacheSubdirs, topLevelOnly: false},
			{category: "Logs", roots: []string{filepath.Join(home, "Library", "Logs")}},
			{category: "npm Cache", roots: []string{filepath.Join(home, ".npm")}},
			{category: "Yarn Cache", roots: []string{filepath.Join(home, "Library", "Caches", "Yarn"), filepath.Join(home, ".yarn", "cache")}},
			{category: "pnpm Store", roots: []string{filepath.Join(home, "Library", "pnpm", "store")}},
			{category: "Angular Cache", roots: []string{filepath.Join(home, ".angular", "cache")}},
			{category: "Homebrew Cache", roots: []string{filepath.Join(home, "Library", "Caches", "Homebrew")}},
			{category: "Go Build Cache", roots: []string{filepath.Join(home, "Library", "Caches", "go-build")}},
			{category: "Xcode DerivedData", roots: []string{filepath.Join(home, "Library", "Developer", "Xcode", "DerivedData")}},
			{category: "CoreSimulator Cache", roots: []string{filepath.Join(home, "Library", "Developer", "CoreSimulator", "Caches")}},
		}
	case "windows":
		return []junkTarget{
			{category: "System Temp", roots: []string{os.TempDir()}, olderThan: 3},
			{category: "npm Cache", roots: []string{filepath.Join(home, "AppData", "Local", "npm-cache")}},
			{category: "Yarn Cache", roots: []string{filepath.Join(home, "AppData", "Local", "Yarn", "Cache")}},
			{category: "pnpm Store", roots: []string{filepath.Join(home, "AppData", "Local", "pnpm", "store")}},
		}
	default:
		return []junkTarget{
			{category: "System Cache", roots: []string{filepath.Join(home, ".cache")}},
			{category: "System Temp", roots: []string{filepath.Join("/", "tmp")}, olderThan: 3},
			{category: "npm Cache", roots: []string{filepath.Join(home, ".npm")}},
			{category: "Yarn Cache", roots: []string{filepath.Join(home, ".yarn", "cache")}},
			{category: "pnpm Store", roots: []string{filepath.Join(home, ".local", "share", "pnpm", "store")}},
		}
	}
}

func scanOldInstallers(ctx context.Context, home string, workers int, onProgress func(int64), add func(models.JunkItem)) error {
	downloads := filepath.Join(home, "Downloads")
	return WalkFiles(ctx, WalkOptions{
		Roots:         existingDirs([]string{downloads}),
		Workers:       workers,
		ProgressEvery: 100,
		OnProgress:    onProgress,
		OnFile: func(file models.FileItem) error {
			ext := strings.ToLower(filepath.Ext(file.Path))
			if _, ok := installerExts[ext]; !ok {
				return nil
			}
			if !isOlderThan(file.ModifiedAt, 14) {
				return nil
			}
			add(models.JunkItem{
				Category:     "Old Installer",
				Path:         file.Path,
				Size:         file.Size,
				LastModified: file.ModifiedAt,
			})
			return nil
		},
	})
}

func scanStaleWorkspaceDirs(ctx context.Context, home string, add func(models.JunkItem)) error {
	for _, root := range workspaceRoots(home) {
		root := root
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if walkErr != nil {
				if errors.Is(walkErr, os.ErrPermission) {
					return filepath.SkipDir
				}
				return nil
			}
			if d == nil || !d.IsDir() {
				return nil
			}

			name := d.Name()
			isAngularCache := name == "cache" && filepath.Base(filepath.Dir(path)) == ".angular"
			if name != "node_modules" && !isAngularCache {
				return nil
			}

			info, err := d.Info()
			if err == nil && isOlderThan(info.ModTime(), 30) {
				category := "Stale node_modules"
				if isAngularCache {
					category = "Stale .angular/cache"
				}
				add(models.JunkItem{
					Category:     category,
					Path:         path,
					Size:         0,
					LastModified: info.ModTime(),
				})
			}
			return filepath.SkipDir
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return nil
}

func workspaceRoots(home string) []string {
	return existingDirs([]string{
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Documents"),
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Projects"),
		filepath.Join(home, "Workspace"),
	})
}

func existingDirs(paths []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		clean := filepath.Clean(p)
		if _, ok := seen[clean]; ok {
			continue
		}
		info, err := os.Stat(clean)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

func topLevelSubdirs(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		paths = append(paths, filepath.Join(root, entry.Name()))
	}
	if len(paths) == 0 {
		return []string{root}
	}
	return paths
}

func pathDepth(path string) int {
	clean := filepath.Clean(path)
	trimmed := strings.Trim(clean, string(filepath.Separator))
	if trimmed == "" {
		return 0
	}
	return len(strings.Split(trimmed, string(filepath.Separator)))
}

func isOlderThan(modifiedAt time.Time, days int) bool {
	return time.Since(modifiedAt) > (time.Duration(days) * 24 * time.Hour)
}
