package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pk-computer-utility/internal/cleaner"
	"pk-computer-utility/internal/models"
	"pk-computer-utility/internal/monitor"
	"pk-computer-utility/internal/scanner"
)

type App struct {
	ctx            context.Context
	cancelTicker   context.CancelFunc
	monitorService *monitor.Service
	cleanerService *cleaner.Service
}

func NewApp() (*App, error) {
	cleanerService, err := cleaner.NewService()
	if err != nil {
		return nil, err
	}

	return &App{
		monitorService: monitor.NewService(),
		cleanerService: cleanerService,
	}, nil
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	tickerCtx, cancel := context.WithCancel(context.Background())
	a.cancelTicker = cancel
	go a.emitSystemMetrics(tickerCtx)
}

func (a *App) Shutdown(_ context.Context) {
	if a.cancelTicker != nil {
		a.cancelTicker()
	}
}

func (a *App) GetSystemMetrics() (models.SystemMetrics, error) {
	return a.monitorService.CollectSystemMetrics(context.Background())
}

func (a *App) ScanJunk() ([]models.FileItem, error) {
	return scanner.ScanJunk(context.Background(), scanner.DefaultWorkers(), a.progressEmitter("junk"))
}

func (a *App) ScanLargeFiles(roots []string, thresholdMB int64) ([]models.FileItem, error) {
	if len(roots) == 0 {
		return nil, errors.New("roots is required")
	}
	threshold := thresholdMB * 1024 * 1024
	if thresholdMB <= 0 {
		threshold = scanner.DefaultLargeFileThreshold
	}
	return scanner.ScanLargeFiles(context.Background(), roots, threshold, scanner.DefaultWorkers(), a.progressEmitter("large_files"))
}

func (a *App) ScanDuplicates(roots []string) ([]models.DuplicateGroup, error) {
	if len(roots) == 0 {
		return nil, errors.New("roots is required")
	}
	return scanner.ScanDuplicates(context.Background(), roots, scanner.DefaultWorkers(), a.progressEmitter("duplicates"))
}

func (a *App) CleanPaths(paths []string, useTrash bool) (models.CleanResult, error) {
	if len(paths) == 0 {
		return models.CleanResult{}, errors.New("paths is required")
	}
	return a.cleanerService.Clean(paths, useTrash)
}

func (a *App) emitSystemMetrics(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			metrics, err := a.monitorService.CollectSystemMetrics(ctx)
			if err != nil {
				if a.ctx != nil {
					runtime.LogErrorf(a.ctx, "system metrics error: %v", err)
				}
				continue
			}
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "system:metrics", metrics)
			}
		}
	}
}

func (a *App) progressEmitter(scanType string) func(scanned int64) {
	return func(scanned int64) {
		if a.ctx == nil {
			return
		}
		payload := map[string]any{
			"type":    scanType,
			"scanned": scanned,
		}
		runtime.EventsEmit(a.ctx, "scan:progress", payload)
	}
}

func (a *App) Ping() string {
	return fmt.Sprintf("pk-computer-utility backend ready at %s", time.Now().Format(time.RFC3339))
}
