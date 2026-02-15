package main

import (
	"context"
	"log"

	"fyne.io/fyne/v2/app"

	"task_notifier/internal/autostart"
	"task_notifier/internal/model"
	"task_notifier/internal/scheduler"
	"task_notifier/internal/singleinstance"
	"task_notifier/internal/storage"
	"task_notifier/internal/ui"
)

func main() {
	// ── Single instance guard ─────────────────────────────────
	// If an old background instance is running, kill it and take over.
	release, err := singleinstance.Lock()
	if err != nil {
		log.Fatalf("failed to acquire single-instance lock: %v", err)
	}
	defer release()

	// ── Database ──────────────────────────────────────────────
	db, err := storage.InitDB()
	if err != nil {
		log.Fatalf("failed to initialise database: %v", err)
	}
	defer db.Close()

	repo := storage.NewTaskRepository(db)

	// ── Autostart ─────────────────────────────────────────────
	if err := autostart.Enable(); err != nil {
		log.Printf("warning: could not register autostart: %v", err)
	}

	// ── Fyne application ─────────────────────────────────────
	fyneApp := app.New()

	// We need a forward reference: the monitor callback uses the UI,
	// and the UI needs the monitor, so we wire them in two steps.
	var appUI *ui.AppUI

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mon := scheduler.NewMonitor(repo, func(task model.Task) {
		// Callback is invoked from the monitor goroutine; schedule
		// the popup to run on the Fyne main thread.
		appUI.ShowTaskPopup(task)
	})

	appUI = ui.NewAppUI(fyneApp, repo, mon)

	// ── Background scheduler ─────────────────────────────────
	go mon.Start(ctx)

	// ── Run ──────────────────────────────────────────────────
	// Use Run() instead of ShowAndRun() so the app lifecycle persists
	// even when the main window is hidden to the system tray.
	appUI.Window.Show()
	fyneApp.Run()
}
