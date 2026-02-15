# Task Notifier — Windows Desktop App

A lightweight Windows desktop application built with **Go**, **Fyne GUI** and **SQLite**.  
Create time-based tasks and get notified with a popup and sound when they are due.

---

## Features

| # | Feature |
|---|---------|
| 1 | **Auto-start with Windows** — the app registers itself to run at login. |
| 2 | **SQLite storage** — all tasks are persisted locally in `%APPDATA%\TaskNotifier\tasks.db`. |
| 3 | **Single-page UI** — every action happens on one screen. |
| 4 | **Switchable embedded view** that displays one of three panels: |
|   | • **Upcoming tasks** (default view) |
|   | • **Resolved tasks** (via *Resolved Tasks* button) |
|   | • **New task form** (via *Create Task* button) |
| 5 | **Inline actions** on each task row: |
|   | • Upcoming tasks → **Resolve** button |
|   | • Resolved tasks → **Delete** button |
| 6 | **Desktop notifications** — when a task's execution time arrives the app plays a system sound and shows a popup containing: |
|   | • **Close (X)** — auto-resolves the task |
|   | • **Resolve** button |
|   | • **Reschedule** with the same date/time selectors used during creation |
| 7 | **Background monitoring** — the app minimises to the system tray on close and continues checking all upcoming tasks, notifying even when the window is hidden. |

---

## Task Model

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `name` | string | Yes | Free-text task name. |
| `execution_date` | datetime (`HH:MM DD/MM/YYYY`) | Yes | When the task is due. |
| `status` | string | Auto | Defaults to `upcoming`. Not shown during creation. |

---

## Project Structure

```
cmd/
  tasknotifier/
    main.go                  # Entry point
internal/
  autostart/
    registry.go              # Windows Registry auto-start (HKCU\...\Run)
  model/
    task.go                  # Task struct & status constants
  notification/
    sound.go                 # Windows MessageBeep via user32.dll
  scheduler/
    monitor.go               # Background goroutine checking due tasks
  singleinstance/
    mutex.go                 # Named mutex to prevent duplicate instances
  storage/
    database.go              # SQLite initialisation & migrations
    repository.go            # CRUD operations for tasks
  ui/
    app.go                   # Main window, system tray, layout
    popup.go                 # Notification popup window
    views.go                 # Upcoming / Resolved / Create views
    widgets.go               # Custom pointer-cursor button
```

---

## Tech Stack

- **Language:** Go
- **GUI:** [Fyne v2](https://fyne.io)
- **Database:** SQLite via [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no CGO for DB)
- **Platform:** Windows (requires GCC/MinGW for Fyne's OpenGL bindings)

---

## Prerequisites

- **Go 1.25+**
- **GCC / MinGW** — required by Fyne (e.g. MSYS2: `C:\msys64\mingw64\bin` on PATH)

---

## Build

```powershell
go mod tidy
go build -ldflags="-H=windowsgui" -o TaskNotifier.exe ./cmd/tasknotifier/
```

The `-H=windowsgui` flag prevents a console window from appearing at runtime.

---

## Run

```powershell
.\TaskNotifier.exe
```

- The main window opens showing **Upcoming Tasks** by default.
- Closing the window hides the app to the **system tray** — it keeps running in the background.
- Right-click the tray icon → **Open** to restore the window, or **Quit** to exit completely.
- On next Windows login the app starts automatically.

---

## Usage

### Create a Task
1. Click **Create Task** (green button, top-right).
2. Enter a task name.
3. Select hour, minute, day, month, and year from the dropdown menus (defaults to the next minute).
4. Click **Save**.

### Resolve a Task
- In the **Upcoming Tasks** view, click the **Resolve** button next to any task.

### Delete a Task
- Click **Resolved Tasks** to view resolved tasks. Click **Delete** next to any task to remove it permanently.

### Notification Popup
When a task's execution time arrives:
- A **system sound** plays.
- A **popup window** appears with:
  - **Resolve** — marks the task as resolved.
  - **Reschedule** — pick a new date/time and the task remains upcoming.
  - **X (close)** — auto-resolves the task.

While a popup is active for a task, no duplicate notifications are triggered.

---

## License

This project is provided as-is for personal use.
