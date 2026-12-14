package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"pk-computer-utility/internal/cleaner"
	"pk-computer-utility/internal/models"
	"pk-computer-utility/internal/monitor"
	"pk-computer-utility/internal/scanner"
)

type AppUI struct {
	window  fyne.Window
	monitor *monitor.Service
	cleaner *cleaner.Service

	cpuBar       *widget.ProgressBar
	cpuLabel     *widget.Label
	memBar       *widget.ProgressBar
	memLabel     *widget.Label
	swapBar      *widget.ProgressBar
	swapLabel    *widget.Label
	thermalLabel *widget.Label
	diskLabel    *widget.Label
	hostLabel    *widget.Label

	junkProgress *widget.Label
	junkStatus   *widget.Label
	junkBusy     *widget.ProgressBarInfinite
	junkList     *widget.CheckGroup
	junkMap      map[string]models.JunkItem

	largeProgress *widget.Label
	largeStatus   *widget.Label
	largeBusy     *widget.ProgressBarInfinite
	largeList     *widget.CheckGroup
	largeMap      map[string]models.FileItem

	dupProgress *widget.Label
	dupStatus   *widget.Label
	dupBusy     *widget.ProgressBarInfinite
	dupList     *widget.CheckGroup
	dupMap      map[string]models.FileItem
	dupGroups   []models.DuplicateGroup
}

func NewAppUI(window fyne.Window, monitorService *monitor.Service, cleanerService *cleaner.Service) *AppUI {
	return &AppUI{
		window:   window,
		monitor:  monitorService,
		cleaner:  cleanerService,
		junkMap:  make(map[string]models.JunkItem),
		largeMap: make(map[string]models.FileItem),
		dupMap:   make(map[string]models.FileItem),
	}
}

func (u *AppUI) Build() {
	systemTab := container.NewTabItem("System Monitor", u.buildSystemMonitorTab())
	junkTab := container.NewTabItem("Junk & Dev Cleaner", u.buildJunkTab())
	largeTab := container.NewTabItem("Large Files (>250MB)", u.buildLargeFilesTab())
	dupTab := container.NewTabItem("Duplicate Finder", u.buildDuplicatesTab())
	u.window.SetContent(container.NewAppTabs(systemTab, junkTab, largeTab, dupTab))
}

func (u *AppUI) StartBackgroundMonitor(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	go func() {
		defer ticker.Stop()
		u.updateSystemMetrics(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				u.updateSystemMetrics(ctx)
			}
		}
	}()
}

func (u *AppUI) buildSystemMonitorTab() fyne.CanvasObject {
	u.cpuBar = widget.NewProgressBar()
	u.cpuLabel = widget.NewLabel("CPU: -")
	u.memBar = widget.NewProgressBar()
	u.memLabel = widget.NewLabel("Memory: -")
	u.swapBar = widget.NewProgressBar()
	u.swapLabel = widget.NewLabel("Swap: -")
	u.thermalLabel = widget.NewLabel("Thermal: -")
	u.diskLabel = widget.NewLabel("Disk: -")
	u.hostLabel = widget.NewLabel("Host: -")

	return container.NewVBox(
		widget.NewLabelWithStyle("Live system status", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		u.cpuLabel, u.cpuBar,
		u.memLabel, u.memBar,
		u.swapLabel, u.swapBar,
		u.thermalLabel,
		u.diskLabel,
		u.hostLabel,
	)
}

func (u *AppUI) buildJunkTab() fyne.CanvasObject {
	u.junkProgress = widget.NewLabel("Scanned files: 0")
	u.junkStatus = widget.NewLabel("Ready")
	u.junkBusy = widget.NewProgressBarInfinite()
	u.junkBusy.Hide()
	u.junkList = widget.NewCheckGroup(nil, nil)

	scanBtn := widget.NewButton("Scan Junk", func() {
		u.scanJunk()
	})
	cleanBtn := widget.NewButton("Clean Selected", func() {
		u.cleanJunkSelected()
	})

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Caches, installers, stale node_modules", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, cleanBtn),
			u.junkBusy,
			u.junkProgress,
			u.junkStatus,
		),
		nil, nil, nil,
		container.NewVScroll(u.junkList),
	)
}

func (u *AppUI) buildLargeFilesTab() fyne.CanvasObject {
	u.largeProgress = widget.NewLabel("Scanned files: 0")
	u.largeStatus = widget.NewLabel("Ready")
	u.largeBusy = widget.NewProgressBarInfinite()
	u.largeBusy.Hide()
	u.largeList = widget.NewCheckGroup(nil, nil)

	scanBtn := widget.NewButton("Scan Large Files", func() {
		u.scanLargeFiles()
	})
	cleanBtn := widget.NewButton("Delete Selected", func() {
		u.cleanLargeSelected()
	})

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Files larger than 250MB", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, cleanBtn),
			u.largeBusy,
			u.largeProgress,
			u.largeStatus,
		),
		nil, nil, nil,
		container.NewVScroll(u.largeList),
	)
}

func (u *AppUI) buildDuplicatesTab() fyne.CanvasObject {
	u.dupProgress = widget.NewLabel("Scanned files: 0")
	u.dupStatus = widget.NewLabel("Ready")
	u.dupBusy = widget.NewProgressBarInfinite()
	u.dupBusy.Hide()
	u.dupList = widget.NewCheckGroup(nil, nil)

	scanBtn := widget.NewButton("Scan Duplicates", func() {
		u.scanDuplicates()
	})
	smartSelectBtn := widget.NewButton("Smart Select Duplicates", func() {
		u.smartSelectDuplicates()
	})
	cleanBtn := widget.NewButton("Delete Selected", func() {
		u.cleanDuplicateSelected()
	})

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Duplicate files by size + partial/full hash", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, smartSelectBtn, cleanBtn),
			u.dupBusy,
			u.dupProgress,
			u.dupStatus,
		),
		nil, nil, nil,
		container.NewVScroll(u.dupList),
	)
}

func (u *AppUI) updateSystemMetrics(ctx context.Context) {
	metrics, err := u.monitor.CollectSystemMetrics(ctx)
	if err != nil {
		fyne.Do(func() {
			u.hostLabel.SetText("Host: failed to collect metrics")
		})
		return
	}

	var firstDisk string
	if len(metrics.Disks) > 0 {
		d := metrics.Disks[0]
		firstDisk = fmt.Sprintf("%s used %.1f%% (%s/%s)", d.Path, d.UsedPercent, formatBytes(d.Used), formatBytes(d.Total))
	} else {
		firstDisk = "n/a"
	}

	thermal := metrics.Thermal.Status
	if metrics.Thermal.Celsius != nil {
		thermal = fmt.Sprintf("%.1f°C (%s)", *metrics.Thermal.Celsius, metrics.Thermal.Source)
	}
	if thermal == "" {
		thermal = "n/a"
	}

	fyne.Do(func() {
		u.cpuBar.SetValue(metrics.CPUPercent / 100.0)
		u.cpuLabel.SetText(fmt.Sprintf("CPU: %.1f%%", metrics.CPUPercent))

		memRatio := ratio(metrics.MemoryUsed, metrics.MemoryTotal)
		u.memBar.SetValue(memRatio)
		u.memLabel.SetText(fmt.Sprintf("Memory: %s / %s", formatBytes(metrics.MemoryUsed), formatBytes(metrics.MemoryTotal)))

		swapRatio := ratio(metrics.SwapUsed, metrics.SwapTotal)
		u.swapBar.SetValue(swapRatio)
		u.swapLabel.SetText(fmt.Sprintf("Swap: %s / %s", formatBytes(metrics.SwapUsed), formatBytes(metrics.SwapTotal)))

		u.thermalLabel.SetText("Thermal: " + thermal)
		u.diskLabel.SetText("Disk: " + firstDisk)
		u.hostLabel.SetText(fmt.Sprintf("Host: %s | %s %s | uptime %s", metrics.Host.Hostname, metrics.Host.Platform, metrics.Host.PlatformVersion, formatDuration(metrics.Host.UptimeSeconds)))
	})
}

func (u *AppUI) scanJunk() {
	fyne.Do(func() {
		u.junkBusy.Show()
		u.junkStatus.SetText("Scanning...")
		u.junkProgress.SetText("Scanned files: 0")
	})

	go func() {
		items, err := scanner.ScanJunk(context.Background(), scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() {
				u.junkProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned))
			})
		})
		if err != nil {
			fyne.Do(func() {
				u.junkBusy.Hide()
				u.junkStatus.SetText("Scan failed: " + err.Error())
			})
			return
		}

		options := make([]string, 0, len(items))
		lookup := make(map[string]models.JunkItem, len(items))
		for _, item := range items {
			label := fileLabel(item.Path, item.Size)
			options = append(options, label)
			lookup[label] = item
		}
		fyne.Do(func() {
			u.junkMap = lookup
			u.junkList.Options = options
			u.junkList.Selected = nil
			u.junkList.Refresh()
			u.junkBusy.Hide()
			u.junkStatus.SetText(fmt.Sprintf("Found %d junk candidates", len(items)))
		})
	}()
}

func (u *AppUI) scanLargeFiles() {
	roots := defaultScanRoots()
	fyne.Do(func() {
		u.largeBusy.Show()
		u.largeStatus.SetText("Scanning...")
		u.largeProgress.SetText("Scanned files: 0")
	})

	go func() {
		items, err := scanner.ScanLargeFiles(context.Background(), roots, scanner.DefaultLargeFileThreshold, scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() {
				u.largeProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned))
			})
		})
		if err != nil {
			fyne.Do(func() {
				u.largeBusy.Hide()
				u.largeStatus.SetText("Scan failed: " + err.Error())
			})
			return
		}

		options := make([]string, 0, len(items))
		lookup := make(map[string]models.FileItem, len(items))
		for _, item := range items {
			label := fileLabel(item.Path, item.Size)
			options = append(options, label)
			lookup[label] = item
		}
		fyne.Do(func() {
			u.largeMap = lookup
			u.largeList.Options = options
			u.largeList.Selected = nil
			u.largeList.Refresh()
			u.largeBusy.Hide()
			u.largeStatus.SetText(fmt.Sprintf("Found %d large files", len(items)))
		})
	}()
}

func (u *AppUI) scanDuplicates() {
	roots := defaultScanRoots()
	fyne.Do(func() {
		u.dupBusy.Show()
		u.dupStatus.SetText("Scanning...")
		u.dupProgress.SetText("Scanned files: 0")
	})

	go func() {
		groups, err := scanner.ScanDuplicates(context.Background(), roots, scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() {
				u.dupProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned))
			})
		})
		if err != nil {
			fyne.Do(func() {
				u.dupBusy.Hide()
				u.dupStatus.SetText("Scan failed: " + err.Error())
			})
			return
		}

		options := make([]string, 0)
		lookup := make(map[string]models.FileItem)
		for _, g := range groups {
			for _, file := range g.Files {
				label := fmt.Sprintf("[dup %s] %s", shortHash(g.Hash), fileLabel(file.Path, file.Size))
				options = append(options, label)
				lookup[label] = file
			}
		}
		fyne.Do(func() {
			u.dupGroups = groups
			u.dupMap = lookup
			u.dupList.Options = options
			u.dupList.Selected = nil
			u.dupList.Refresh()
			u.dupBusy.Hide()
			u.dupStatus.SetText(fmt.Sprintf("Found %d duplicate groups", len(groups)))
		})
	}()
}

func (u *AppUI) cleanJunkSelected() {
	paths := selectedJunkPaths(u.junkList.Selected, u.junkMap)
	u.confirmAndDelete(paths, func(summary string) {
		u.junkStatus.SetText(summary)
	})
}

func (u *AppUI) cleanLargeSelected() {
	paths := selectedFilePaths(u.largeList.Selected, u.largeMap)
	u.confirmAndDelete(paths, func(summary string) {
		u.largeStatus.SetText(summary)
	})
}

func (u *AppUI) cleanDuplicateSelected() {
	paths := selectedFilePaths(u.dupList.Selected, u.dupMap)
	u.confirmAndDelete(paths, func(summary string) {
		u.dupStatus.SetText(summary)
	})
}

func (u *AppUI) smartSelectDuplicates() {
	selected := make([]string, 0)
	pathToLabel := make(map[string]string, len(u.dupMap))
	for label, file := range u.dupMap {
		pathToLabel[file.Path] = label
	}

	for _, group := range u.dupGroups {
		if len(group.Files) < 2 {
			continue
		}
		files := append([]models.FileItem(nil), group.Files...)
		sort.Slice(files, func(i, j int) bool {
			return files[i].ModifiedAt.Before(files[j].ModifiedAt)
		})
		for _, file := range files[1:] {
			if label, ok := pathToLabel[file.Path]; ok {
				selected = append(selected, label)
			}
		}
	}

	fyne.Do(func() {
		u.dupList.Selected = selected
		u.dupList.Refresh()
		u.dupStatus.SetText(fmt.Sprintf("Smart selected %d files", len(selected)))
	})
}

func (u *AppUI) confirmAndDelete(paths []string, onDone func(summary string)) {
	if len(paths) == 0 {
		onDone("No files selected")
		return
	}

	dialog.ShowConfirm(
		"Confirm Delete",
		fmt.Sprintf("Delete %d selected items permanently?", len(paths)),
		func(ok bool) {
			if !ok {
				onDone("Delete cancelled")
				return
			}
			go func() {
				result, err := u.cleaner.Clean(paths, true)
				if err != nil {
					fyne.Do(func() {
						onDone("Delete failed: " + err.Error())
					})
					return
				}
				fyne.Do(func() {
					onDone(fmt.Sprintf("Deleted %d items, failed %d, freed %s", len(result.DeletedPaths), len(result.Failed), formatBytes(result.FreedBytes)))
				})
			}()
		},
		u.window,
	)
}

func selectedJunkPaths(selected []string, items map[string]models.JunkItem) []string {
	paths := make([]string, 0, len(selected))
	for _, key := range selected {
		if item, ok := items[key]; ok {
			paths = append(paths, item.Path)
		}
	}
	return paths
}

func selectedFilePaths(selected []string, items map[string]models.FileItem) []string {
	paths := make([]string, 0, len(selected))
	for _, key := range selected {
		if item, ok := items[key]; ok {
			paths = append(paths, item.Path)
		}
	}
	return paths
}

func defaultScanRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return []string{"."}
	}

	candidates := []string{
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Documents"),
	}
	roots := make([]string, 0, len(candidates))
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			roots = append(roots, p)
		}
	}
	if len(roots) == 0 {
		roots = append(roots, home)
	}
	return roots
}

func fileLabel(path string, size int64) string {
	return fmt.Sprintf("%s (%s)", path, formatBytes(uint64(max64(0, size))))
}

func shortHash(h string) string {
	if len(h) <= 8 {
		return h
	}
	parts := strings.SplitN(h, ":", 2)
	if len(parts) == 2 && len(parts[1]) > 8 {
		return parts[1][:8]
	}
	return h[:8]
}

func ratio(used, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return float64(used) / float64(total)
}

func formatBytes(size uint64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := uint64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func formatDuration(seconds uint64) string {
	d := time.Duration(seconds) * time.Second
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh%dm", h, m)
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
