package ui

import (
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"task_notifier/internal/model"
	"task_notifier/internal/notification"
)

const (
	popupWidth  = 420
	popupHeight = 350
)

// ShowTaskPopup opens a secondary window notifying the user that a task is due.
// Closing the window via "X" auto-resolves the task.
func (u *AppUI) ShowTaskPopup(task model.Task) {
	notification.PlayAlertSound()

	popup := u.App.NewWindow(fmt.Sprintf("Task Due: %s", task.Name))
	popup.Resize(fyne.NewSize(popupWidth, popupHeight))
	popup.SetFixedSize(true)
	popup.CenterOnScreen()

	// --- Resolve button ---
	resolveBtn := NewPointerButton("Resolve", func() {
		u.resolveAndClose(task.ID, popup)
	})
	resolveBtn.Importance = widget.SuccessImportance
	resolveBtn.Icon = theme.ConfirmIcon()

	// --- Reschedule section with dropdowns ---
	hourSel, minuteSel, daySel, monthSel, yearSel := newDateTimeSelects()

	statusLabel := widget.NewLabel("")

	rescheduleBtn := NewPointerButton("Reschedule", func() {
		newDate, err := parseSelectFields(hourSel.Selected, minuteSel.Selected, daySel.Selected, monthSel.Selected, yearSel.Selected)
		if err != nil {
			statusLabel.SetText(err.Error())
			return
		}
		if err := u.Repo.Reschedule(task.ID, newDate); err != nil {
			log.Printf("ui: error rescheduling task %d: %v", task.ID, err)
			statusLabel.SetText("Reschedule failed.")
			return
		}
		u.Monitor.MarkPopupDismissed(task.ID)
		popup.SetOnClosed(func() {}) // prevent auto-resolve on close
		popup.Close()
		u.ShowUpcoming()
	})
	rescheduleBtn.Importance = widget.HighImportance

	timeRow := container.NewHBox(
		widget.NewLabel("Time:"),
		hourSel, widget.NewLabel(":"), minuteSel,
	)
	dateRow := container.NewHBox(
		widget.NewLabel("Date:"),
		daySel, widget.NewLabel("/"), monthSel, widget.NewLabel("/"), yearSel,
	)

	content := container.NewVBox(
		widget.NewLabelWithStyle(task.Name, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel(fmt.Sprintf("Scheduled: %s", task.ExecutionDate.Format(dateDisplayFormat))),
		widget.NewSeparator(),
		resolveBtn,
		widget.NewSeparator(),
		widget.NewLabel("Reschedule:"),
		timeRow,
		dateRow,
		container.NewHBox(rescheduleBtn, layout.NewSpacer()),
		statusLabel,
	)

	popup.SetContent(content)

	// Closing via "X" auto-resolves the task.
	popup.SetOnClosed(func() {
		u.resolveFromPopup(task.ID)
	})

	popup.Show()
	popup.RequestFocus()
}

// resolveAndClose resolves a task, marks the popup dismissed, and closes the window.
func (u *AppUI) resolveAndClose(taskID int64, popup fyne.Window) {
	// Unset OnClosed so we don't double-resolve.
	popup.SetOnClosed(func() {})

	if err := u.Repo.Resolve(taskID); err != nil {
		log.Printf("ui: error resolving task %d from popup: %v", taskID, err)
	}
	u.Monitor.MarkPopupDismissed(taskID)
	popup.Close()
	u.ShowUpcoming()
}

// resolveFromPopup resolves a task when the user closes the popup via "X".
func (u *AppUI) resolveFromPopup(taskID int64) {
	if err := u.Repo.Resolve(taskID); err != nil {
		log.Printf("ui: error auto-resolving task %d: %v", taskID, err)
	}
	u.Monitor.MarkPopupDismissed(taskID)
	u.ShowUpcoming()
}
