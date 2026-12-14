package scanner

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"pk-computer-utility/internal/models"
)

type WalkOptions struct {
	Roots         []string
	Workers       int
	SkipDir       func(path string, d fs.DirEntry) bool
	ProgressEvery int64
	OnProgress    func(scanned int64)
	OnFile        func(item models.FileItem) error
}

func DefaultWorkers() int {
	n := runtime.NumCPU()
	if n < 2 {
		return 2
	}
	return n
}

func WalkFiles(ctx context.Context, opts WalkOptions) error {
	if opts.OnFile == nil {
		return nil
	}

	workers := opts.Workers
	if workers <= 0 {
		workers = DefaultWorkers()
	}
	progressEvery := opts.ProgressEvery
	if progressEvery <= 0 {
		progressEvery = 200
	}

	paths := make(chan string, workers*4)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	var scanned int64

	sendErr := func(err error) {
		if err == nil {
			return
		}
		select {
		case errCh <- err:
		default:
		}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range paths {
				select {
				case <-ctx.Done():
					return
				default:
				}

				info, err := os.Stat(path)
				if err != nil {
					if errors.Is(err, os.ErrPermission) {
						continue
					}
					sendErr(err)
					continue
				}

				item := models.FileItem{
					Path:       path,
					Size:       info.Size(),
					ModifiedAt: info.ModTime(),
					IsDir:      info.IsDir(),
				}
				if err := opts.OnFile(item); err != nil {
					sendErr(err)
				}

				current := atomic.AddInt64(&scanned, 1)
				if opts.OnProgress != nil && current%progressEvery == 0 {
					opts.OnProgress(current)
				}
			}
		}()
	}

	for _, root := range opts.Roots {
		root := root
		if root == "" {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if walkErr != nil {
				if errors.Is(walkErr, os.ErrPermission) {
					if d != nil && d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				return nil
			}

			if d == nil {
				return nil
			}

			if d.IsDir() && opts.SkipDir != nil && opts.SkipDir(path, d) {
				return filepath.SkipDir
			}

			if d.IsDir() {
				return nil
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case paths <- path:
				return nil
			}
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			close(paths)
			wg.Wait()
			return err
		}
	}

	close(paths)
	wg.Wait()

	select {
	case err := <-errCh:
		return err
	default:
	}

	if opts.OnProgress != nil {
		opts.OnProgress(atomic.LoadInt64(&scanned))
	}
	return nil
}

func isOlderThan(modifiedAt time.Time, days int) bool {
	return time.Since(modifiedAt) > (time.Duration(days) * 24 * time.Hour)
}
