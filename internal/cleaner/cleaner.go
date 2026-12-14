package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Bios-Marcel/wastebasket/v2"

	"pk-computer-utility/internal/models"
)

type Service struct {
	protectedPaths map[string]struct{}
}

func NewService() (*Service, error) {
	protected := defaultProtectedPaths()
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	protected[normalizePath(home)] = struct{}{}
	return &Service{protectedPaths: protected}, nil
}

func (s *Service) Clean(paths []string, useTrash bool) (models.CleanResult, error) {
	result := models.CleanResult{
		DeletedPaths: make([]string, 0, len(paths)),
		Failed:       map[string]string{},
		UsedTrash:    useTrash,
	}

	for _, path := range paths {
		clean := filepath.Clean(path)
		if err := s.validatePath(clean); err != nil {
			result.Failed[path] = err.Error()
			continue
		}

		freed, sizeErr := estimatePathSize(clean)
		if sizeErr != nil && !os.IsNotExist(sizeErr) {
			result.Failed[path] = sizeErr.Error()
			continue
		}

		var deleteErr error
		if useTrash {
			deleteErr = wastebasket.Trash(clean)
		} else {
			deleteErr = os.RemoveAll(clean)
		}
		if deleteErr != nil {
			result.Failed[path] = deleteErr.Error()
			continue
		}

		result.DeletedPaths = append(result.DeletedPaths, clean)
		result.FreedBytes += freed
	}

	return result, nil
}

func (s *Service) validatePath(path string) error {
	norm := normalizePath(path)
	if _, ok := s.protectedPaths[norm]; ok {
		return fmt.Errorf("protected path cannot be deleted: %s", path)
	}

	for protected := range s.protectedPaths {
		if hasPathPrefix(norm, protected) {
			return fmt.Errorf("path is inside protected path: %s", path)
		}
	}
	return nil
}

func defaultProtectedPaths() map[string]struct{} {
	protected := map[string]struct{}{}
	switch runtime.GOOS {
	case "windows":
		for _, p := range []string{
			`C:\Windows`,
			`C:\Program Files`,
			`C:\Program Files (x86)`,
			`C:\Users`,
		} {
			protected[normalizePath(p)] = struct{}{}
		}
	default:
		for _, p := range []string{
			"/System",
			"/usr",
			"/bin",
			"/sbin",
			"/etc",
			"/Library",
			"/Applications",
			"/",
		} {
			protected[normalizePath(p)] = struct{}{}
		}
	}
	return protected
}

func normalizePath(path string) string {
	clean := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

func hasPathPrefix(path, prefix string) bool {
	if path == prefix {
		return true
	}
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(path, prefix+`\`)
	}
	return strings.HasPrefix(path, prefix+"/")
}

func estimatePathSize(path string) (uint64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}

	if !info.IsDir() {
		return uint64(info.Size()), nil
	}

	var total uint64
	err = filepath.Walk(path, func(_ string, walkInfo os.FileInfo, walkErr error) error {
		if walkErr != nil {
			if os.IsPermission(walkErr) {
				return nil
			}
			return walkErr
		}
		if walkInfo == nil || walkInfo.IsDir() {
			return nil
		}
		total += uint64(walkInfo.Size())
		return nil
	})
	return total, err
}
