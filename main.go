package main

import (
	"context"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"

	"pk-computer-utility/internal/cleaner"
	"pk-computer-utility/internal/monitor"
	"pk-computer-utility/internal/ui"
)

func main() {
	monitorService := monitor.NewService()
	cleanerService, err := cleaner.NewService()
	if err != nil {
		log.Fatalf("failed to initialize cleaner service: %v", err)
	}

	fyneApp := app.NewWithID("com.superpck.pk-computer-utility")
	fyneApp.Settings().SetTheme(theme.DefaultTheme())
	window := fyneApp.NewWindow("pk-computer-utility")
	window.Resize(fyne.NewSize(1080, 740))

	appUI := ui.NewAppUI(window, monitorService, cleanerService)
	appUI.Build()

	ctx, cancel := context.WithCancel(context.Background())
	window.SetOnClosed(func() {
		cancel()
	})
	appUI.StartBackgroundMonitor(ctx)
	window.ShowAndRun()
}
