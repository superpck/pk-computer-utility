package ui

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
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
	junkTotal    *widget.Label
	junkCancel   context.CancelFunc

	largeProgress *widget.Label
	largeStatus   *widget.Label
	largeBusy     *widget.ProgressBarInfinite
	largeList     *widget.CheckGroup
	largeMap      map[string]models.FileItem
	largeCancel   context.CancelFunc

	dupProgress *widget.Label
	dupStatus   *widget.Label
	dupBusy     *widget.ProgressBarInfinite
	dupList     *widget.CheckGroup
	dupMap      map[string]models.FileItem
	dupGroups   []models.DuplicateGroup
	dupCancel   context.CancelFunc

	useDarkTheme bool
	mu           sync.Mutex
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
	systemTab := container.NewTabItemWithIcon("System Monitor", theme.ComputerIcon(), u.buildSystemMonitorTab())
	junkTab := container.NewTabItemWithIcon("Junk & Dev Cleaner", theme.DeleteIcon(), u.buildJunkTab())
	largeTab := container.NewTabItemWithIcon("Large Files (>250MB)", theme.FolderIcon(), u.buildLargeFilesTab())
	dupTab := container.NewTabItemWithIcon("Duplicate Finder", theme.ContentCopyIcon(), u.buildDuplicatesTab())
	tabs := container.NewAppTabs(systemTab, junkTab, largeTab, dupTab)

	title := widget.NewLabelWithStyle("pk-computer-utility", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	themeSwitch := widget.NewCheck("Dark Theme", func(enabled bool) {
		u.useDarkTheme = enabled
		if app := fyne.CurrentApp(); app != nil {
			app.Settings().SetTheme(&variantTheme{variant: theme.VariantLight})
			if enabled {
				app.Settings().SetTheme(&variantTheme{variant: theme.VariantDark})
			}
		}
	})
	themeSwitch.SetChecked(true)
	header := container.NewHBox(widget.NewIcon(theme.HomeIcon()), title, layout.NewSpacer(), themeSwitch)

	u.window.SetContent(container.NewBorder(header, nil, nil, nil, tabs))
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

	return container.NewPadded(container.NewGridWithColumns(2,
		u.metricCard("CPU", u.cpuLabel, u.cpuBar),
		u.metricCard("Memory", u.memLabel, u.memBar),
		u.metricCard("Swap", u.swapLabel, u.swapBar),
		u.metricCard("Thermal", u.thermalLabel),
		u.metricCard("Disk Partitions", u.diskLabel),
		u.metricCard("Host", u.hostLabel),
	))
}

func (u *AppUI) buildJunkTab() fyne.CanvasObject {
	u.junkProgress = widget.NewLabel("Scanned files: 0")
	u.junkStatus = widget.NewLabel("Ready")
	u.junkBusy = widget.NewProgressBarInfinite()
	u.junkBusy.Hide()
	u.junkList = widget.NewCheckGroup(nil, func(_ []string) {
		u.updateJunkSelectedTotal()
	})
	u.junkTotal = widget.NewLabelWithStyle("Reclaimable: 0 B", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	scanBtn := widget.NewButton("Scan", func() {
		u.scanJunk()
	})
	cancelBtn := widget.NewButton("Cancel", func() {
		u.cancelJunkScan()
	})
	cleanBtn := widget.NewButton("Clean Selected", func() {
		u.cleanJunkSelected()
	})

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Category | Path | Last Modified | Size", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, cancelBtn, cleanBtn),
			u.junkBusy,
			u.junkProgress,
			u.junkStatus,
			u.metricCard("Total Reclaimable Space", u.junkTotal),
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

	scanBtn := widget.NewButton("Scan", func() { u.scanLargeFiles() })
	cancelBtn := widget.NewButton("Cancel", func() { u.cancelLargeScan() })
	cleanBtn := widget.NewButton("Clean Selected", func() { u.cleanLargeSelected() })

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Large files in user folders", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, cancelBtn, cleanBtn),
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

	scanBtn := widget.NewButton("Scan", func() { u.scanDuplicates() })
	cancelBtn := widget.NewButton("Cancel", func() { u.cancelDupScan() })
	smartBtn := widget.NewButton("Smart Select Duplicates", func() { u.smartSelectDuplicates() })
	cleanBtn := widget.NewButton("Clean Selected", func() { u.cleanDuplicateSelected() })

	return container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Grouped duplicates (size -> partial hash -> full hash)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(scanBtn, cancelBtn, smartBtn, cleanBtn),
			u.dupBusy,
			u.dupProgress,
			u.dupStatus,
		),
		nil, nil, nil,
		container.NewVScroll(u.dupList),
	)
}

func (u *AppUI) metricCard(title string, rows ...fyne.CanvasObject) fyne.CanvasObject {
	body := make([]fyne.CanvasObject, 0, len(rows)+1)
	body = append(body, widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	body = append(body, rows...)
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	return container.NewMax(bg, container.NewPadded(container.NewVBox(body...)))
}

func (u *AppUI) scanJunk() {
	u.cancelJunkScan()
	ctx, cancel := context.WithCancel(context.Background())
	u.junkCancel = cancel

	fyne.Do(func() {
		u.junkBusy.Show()
		u.junkStatus.SetText("Scanning...")
		u.junkProgress.SetText("Scanned files: 0")
	})

	go func() {
		items, err := scanner.ScanJunk(ctx, scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() { u.junkProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned)) })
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
		var reclaim uint64
		for _, item := range items {
			label := junkLabel(item)
			options = append(options, label)
			lookup[label] = item
			reclaim += uint64(max64(0, item.Size))
		}
		fyne.Do(func() {
			u.junkMap = lookup
			u.junkList.Options = options
			u.junkList.Selected = nil
			u.junkList.Refresh()
			u.junkBusy.Hide()
			u.junkTotal.SetText("Reclaimable: " + formatBytes(reclaim))
			u.junkStatus.SetText(fmt.Sprintf("Found %d junk candidates", len(items)))
		})
	}()
}

func (u *AppUI) scanLargeFiles() {
	u.cancelLargeScan()
	ctx, cancel := context.WithCancel(context.Background())
	u.largeCancel = cancel
	roots := defaultScanRoots()

	fyne.Do(func() {
		u.largeBusy.Show()
		u.largeStatus.SetText("Scanning...")
		u.largeProgress.SetText("Scanned files: 0")
	})

	go func() {
		items, err := scanner.ScanLargeFiles(ctx, roots, scanner.DefaultLargeFileThreshold, scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() { u.largeProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned)) })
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
	u.cancelDupScan()
	ctx, cancel := context.WithCancel(context.Background())
	u.dupCancel = cancel
	roots := defaultScanRoots()

	fyne.Do(func() {
		u.dupBusy.Show()
		u.dupStatus.SetText("Scanning...")
		u.dupProgress.SetText("Scanned files: 0")
	})

	go func() {
		groups, err := scanner.ScanDuplicates(ctx, roots, scanner.DefaultWorkers(), func(scanned int64) {
			fyne.Do(func() { u.dupProgress.SetText(fmt.Sprintf("Scanned files: %d", scanned)) })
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
		for idx, g := range groups {
			header := fmt.Sprintf("----- Group %d (%d files, %s each) -----", idx+1, len(g.Files), formatBytes(uint64(g.Size)))
			options = append(options, header)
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

func (u *AppUI) cancelJunkScan() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.junkCancel != nil {
		u.junkCancel()
		u.junkCancel = nil
	}
}

func (u *AppUI) cancelLargeScan() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.largeCancel != nil {
		u.largeCancel()
		u.largeCancel = nil
	}
}

func (u *AppUI) cancelDupScan() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.dupCancel != nil {
		u.dupCancel()
		u.dupCancel = nil
	}
}

func (u *AppUI) updateSystemMetrics(ctx context.Context) {
	metrics, err := u.monitor.CollectSystemMetrics(ctx)
	if err != nil {
		fyne.Do(func() {
			u.hostLabel.SetText("Host: failed to collect metrics")
		})
		return
	}

	diskParts := make([]string, 0, len(metrics.Disks))
	for _, d := range metrics.Disks {
		diskParts = append(diskParts, fmt.Sprintf("%s %.1f%%", d.Path, d.UsedPercent))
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
		u.cpuLabel.SetText(fmt.Sprintf("%s %.1f%%", usageBadge(metrics.CPUPercent), metrics.CPUPercent))

		memPct := ratio(metrics.MemoryUsed, metrics.MemoryTotal) * 100
		u.memBar.SetValue(memPct / 100)
		u.memLabel.SetText(fmt.Sprintf("%s %s / %s", usageBadge(memPct), formatBytes(metrics.MemoryUsed), formatBytes(metrics.MemoryTotal)))

		swapPct := ratio(metrics.SwapUsed, metrics.SwapTotal) * 100
		u.swapBar.SetValue(swapPct / 100)
		u.swapLabel.SetText(fmt.Sprintf("%s %s / %s", usageBadge(swapPct), formatBytes(metrics.SwapUsed), formatBytes(metrics.SwapTotal)))

		u.thermalLabel.SetText(thermal)
		u.diskLabel.SetText(strings.Join(diskParts, " | "))
		u.hostLabel.SetText(fmt.Sprintf("%s | %s %s | uptime %s", metrics.Host.Hostname, metrics.Host.Platform, metrics.Host.PlatformVersion, formatDuration(metrics.Host.UptimeSeconds)))
	})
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

	useTrash := widget.NewCheck("Move to OS Trash (recommended)", nil)
	useTrash.SetChecked(true)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Delete %d selected items?", len(paths))),
		useTrash,
	)

	dialog.ShowCustomConfirm(
		"Confirm Clean",
		"Clean",
		"Cancel",
		content,
		func(ok bool) {
			if !ok {
				onDone("Delete cancelled")
				return
			}
			go func() {
				result, err := u.cleaner.Clean(paths, useTrash.Checked, true)
				if err != nil {
					fyne.Do(func() { onDone("Delete failed: " + err.Error()) })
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

func (u *AppUI) updateJunkSelectedTotal() {
	var total uint64
	for _, option := range u.junkList.Selected {
		item, ok := u.junkMap[option]
		if !ok {
			continue
		}
		total += uint64(max64(0, item.Size))
	}
	u.junkTotal.SetText("Selected Reclaimable: " + formatBytes(total))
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

func junkLabel(item models.JunkItem) string {
	return fmt.Sprintf("[%s] %s | %s | %s", item.Category, item.Path, item.LastModified.Format("2006-01-02 15:04"), formatBytes(uint64(max64(0, item.Size))))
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

func usageBadge(pct float64) string {
	switch {
	case pct >= 90:
		return "🔴"
	case pct >= 70:
		return "🟠"
	default:
		return "🟢"
	}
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

type variantTheme struct {
	variant fyne.ThemeVariant
}

func (t *variantTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(name, t.variant)
}

func (t *variantTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *variantTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *variantTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
