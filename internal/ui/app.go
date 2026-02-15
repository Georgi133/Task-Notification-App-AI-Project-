package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"task_notifier/internal/scheduler"
	"task_notifier/internal/storage"
)

const (
	windowWidth  = 620
	windowHeight = 500
	windowTitle  = "Task Notifier"
)

// AppUI holds all the pieces needed to render and control the main window.
type AppUI struct {
	App     fyne.App
	Window  fyne.Window
	Repo    *storage.TaskRepository
	Monitor *scheduler.Monitor

	// dynamicArea is the container whose content is swapped between views.
	dynamicArea *fyne.Container
}

// NewAppUI constructs the main application window and returns an AppUI
// ready for Show().
func NewAppUI(app fyne.App, repo *storage.TaskRepository, monitor *scheduler.Monitor) *AppUI {
	win := app.NewWindow(windowTitle)
	win.Resize(fyne.NewSize(windowWidth, windowHeight))
	win.SetFixedSize(true)

	ui := &AppUI{
		App:     app,
		Window:  win,
		Repo:    repo,
		Monitor: monitor,
	}

	ui.dynamicArea = container.NewStack()
	ui.buildLayout()
	ui.setupSystemTray()
	ui.ShowUpcoming() // default view

	return ui
}

// buildLayout creates the top button bar and the dynamic content area.
func (u *AppUI) buildLayout() {
	btnUpcoming := NewPointerButton("Upcoming Tasks", func() {
		u.ShowUpcoming()
	})
	btnUpcoming.Importance = widget.HighImportance

	btnResolved := NewPointerButton("Resolved Tasks", func() {
		u.ShowResolved()
	})
	btnResolved.Importance = widget.HighImportance

	btnCreate := NewPointerButton("Create Task", func() {
		u.ShowCreateTask()
	})
	btnCreate.Importance = widget.SuccessImportance
	btnCreate.Icon = theme.ContentAddIcon()

	topBar := container.NewHBox(btnUpcoming, btnResolved, layout.NewSpacer(), btnCreate)
	topSection := container.NewVBox(topBar, widget.NewSeparator())

	content := container.NewBorder(topSection, nil, nil, nil, u.dynamicArea)
	u.Window.SetContent(content)
}

// setDynamicContent replaces the content in the dynamic area.
func (u *AppUI) setDynamicContent(obj fyne.CanvasObject) {
	u.dynamicArea.Objects = []fyne.CanvasObject{obj}
	u.dynamicArea.Refresh()
}

// setupSystemTray configures the system tray icon and menu, and intercepts
// the main window close so the app hides to the tray instead of quitting.
func (u *AppUI) setupSystemTray() {
	// Hide window instead of quitting when the user clicks "X".
	u.Window.SetCloseIntercept(func() {
		u.Window.Hide()
	})

	if deskApp, ok := u.App.(desktop.App); ok {
		deskApp.SetSystemTrayIcon(theme.InfoIcon())

		menu := fyne.NewMenu("Task Notifier",
			fyne.NewMenuItem("Open", func() {
				u.Window.Show()
				u.Window.RequestFocus()
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", func() {
				u.App.Quit()
			}),
		)
		deskApp.SetSystemTrayMenu(menu)
	}
}
