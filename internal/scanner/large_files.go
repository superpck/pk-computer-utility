package scanner

import (
	"context"
	"sort"
	"sync"

	"pk-computer-utility/internal/models"
)

const DefaultLargeFileThreshold = int64(250 * 1024 * 1024)

func ScanLargeFiles(ctx context.Context, roots []string, thresholdBytes int64, workers int, onProgress func(int64)) ([]models.FileItem, error) {
	if thresholdBytes <= 0 {
		thresholdBytes = DefaultLargeFileThreshold
	}

	files := make([]models.FileItem, 0, 256)
	var mu sync.Mutex
	err := WalkFiles(ctx, WalkOptions{
		Roots:         roots,
		Workers:       workers,
		ProgressEvery: 200,
		OnProgress:    onProgress,
		OnFile: func(item models.FileItem) error {
			if item.Size >= thresholdBytes {
				mu.Lock()
				files = append(files, item)
				mu.Unlock()
			}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})
	return files, nil
}
