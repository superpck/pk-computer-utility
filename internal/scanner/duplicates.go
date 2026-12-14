package scanner

import (
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"sync"

	"github.com/cespare/xxhash/v2"

	"pk-computer-utility/internal/models"
)

const (
	minDuplicateSize      = int64(1 * 1024 * 1024)
	partialDuplicateBytes = int64(4 * 1024)
)

func ScanDuplicates(ctx context.Context, roots []string, workers int, onProgress func(int64)) ([]models.DuplicateGroup, error) {
	bySize := map[int64][]models.FileItem{}
	var bySizeMu sync.Mutex

	err := WalkFiles(ctx, WalkOptions{
		Roots:         roots,
		Workers:       workers,
		ProgressEvery: 200,
		OnProgress:    onProgress,
		OnFile: func(item models.FileItem) error {
			if item.Size < minDuplicateSize {
				return nil
			}
			bySizeMu.Lock()
			bySize[item.Size] = append(bySize[item.Size], item)
			bySizeMu.Unlock()
			return nil
		},
	})
	if err != nil {
		return nil, err
	}

	type stagedCandidate struct {
		file models.FileItem
	}

	sizeCandidates := make([]stagedCandidate, 0)
	for size, files := range bySize {
		if len(files) < 2 || size < minDuplicateSize {
			continue
		}
		for _, f := range files {
			sizeCandidates = append(sizeCandidates, stagedCandidate{file: f})
		}
	}

	partialGroups := map[string][]models.FileItem{}
	for _, c := range sizeCandidates {
		partial, err := hashFilePrefix(c.file.Path, partialDuplicateBytes)
		if err != nil {
			continue
		}
		key := fmt.Sprintf("%d:%s", c.file.Size, partial)
		partialGroups[key] = append(partialGroups[key], c.file)
	}

	fullGroups := map[string][]models.FileItem{}
	for _, files := range partialGroups {
		if len(files) < 2 {
			continue
		}
		for _, file := range files {
			full, err := hashFullFile(file.Path)
			if err != nil {
				continue
			}
			key := fmt.Sprintf("%d:%s", file.Size, full)
			fullGroups[key] = append(fullGroups[key], file)
		}
	}

	dupes := make([]models.DuplicateGroup, 0)
	for key, files := range fullGroups {
		if len(files) < 2 {
			continue
		}
		group := models.DuplicateGroup{
			Hash:  key,
			Size:  files[0].Size,
			Files: files,
		}
		dupes = append(dupes, group)
	}

	sort.Slice(dupes, func(i, j int) bool {
		return dupes[i].Size > dupes[j].Size
	})
	return dupes, nil
}

func hashFilePrefix(path string, n int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := xxhash.New()
	if _, err := io.CopyN(h, f, n); err != nil && err != io.EOF {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum64()), nil
}

func hashFullFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := xxhash.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum64()), nil
}
