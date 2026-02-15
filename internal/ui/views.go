package ui

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"task_notifier/internal/model"
)

const dateDisplayFormat = "15:04 · 02 Jan 2006"

// ShowUpcoming renders the list of upcoming tasks in the dynamic area.
func (u *AppUI) ShowUpcoming() {
	tasks, err := u.Repo.GetUpcoming()
	if err != nil {
		log.Printf("ui: error loading upcoming tasks: %v", err)
		u.setDynamicContent(widget.NewLabel("Failed to load upcoming tasks."))
		return
	}

	if len(tasks) == 0 {
		u.setDynamicContent(widget.NewLabel("No upcoming tasks."))
		return
	}

	list := container.NewVBox()
	for _, t := range tasks {
		task := t // capture
		row := u.coloredTaskRow(task, "Resolve", widget.SuccessImportance, theme.ConfirmIcon(), func() {
			if err := u.Repo.Resolve(task.ID); err != nil {
				log.Printf("ui: error resolving task %d: %v", task.ID, err)
			}
			u.ShowUpcoming()
		})
		list.Add(row)
	}

	u.setDynamicContent(container.NewVScroll(list))
}

// ShowResolved renders the list of resolved tasks in the dynamic area.
func (u *AppUI) ShowResolved() {
	tasks, err := u.Repo.GetResolved()
	if err != nil {
		log.Printf("ui: error loading resolved tasks: %v", err)
		u.setDynamicContent(widget.NewLabel("Failed to load resolved tasks."))
		return
	}

	if len(tasks) == 0 {
		u.setDynamicContent(widget.NewLabel("No resolved tasks."))
		return
	}

	list := container.NewVBox()
	for _, t := range tasks {
		task := t
		row := u.coloredTaskRow(task, "Delete", widget.DangerImportance, theme.DeleteIcon(), func() {
			if err := u.Repo.Delete(task.ID); err != nil {
				log.Printf("ui: error deleting task %d: %v", task.ID, err)
			}
			u.ShowResolved()
		})
		list.Add(row)
	}

	u.setDynamicContent(container.NewVScroll(list))
}

// ShowCreateTask renders the new-task form in the dynamic area.
func (u *AppUI) ShowCreateTask() {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Task name")

	hourSel, minuteSel, daySel, monthSel, yearSel := newDateTimeSelects()

	statusLabel := widget.NewLabel("")

	saveBtn := NewPointerButton("Save", func() {
		execDate, err := parseSelectFields(hourSel.Selected, minuteSel.Selected, daySel.Selected, monthSel.Selected, yearSel.Selected)
		if err != nil {
			statusLabel.SetText(err.Error())
			return
		}
		name := strings.TrimSpace(nameEntry.Text)
		if name == "" {
			statusLabel.SetText("Task name is required.")
			return
		}

		if _, err := u.Repo.Create(name, execDate); err != nil {
			log.Printf("ui: error creating task: %v", err)
			statusLabel.SetText("Failed to save task.")
			return
		}
		u.ShowUpcoming()
	})
	saveBtn.Importance = widget.SuccessImportance

	timeRow := container.NewHBox(
		widget.NewLabel("Time:"),
		hourSel, widget.NewLabel(":"), minuteSel,
	)
	dateRow := container.NewHBox(
		widget.NewLabel("Date:"),
		daySel, widget.NewLabel("/"), monthSel, widget.NewLabel("/"), yearSel,
	)

	form := container.NewVBox(
		widget.NewLabel("Create New Task"),
		widget.NewSeparator(),
		nameEntry,
		timeRow,
		dateRow,
		saveBtn,
		statusLabel,
	)

	u.setDynamicContent(form)
}

// coloredTaskRow builds a row: task name (bold, left) + date (right of name) + colored action button (far right).
func (u *AppUI) coloredTaskRow(task model.Task, btnLabel string, importance widget.Importance, icon fyne.Resource, action func()) *fyne.Container {
	nameLabel := widget.NewLabel(task.Name)
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}

	dateLabel := widget.NewLabel(task.ExecutionDate.Format(dateDisplayFormat))

	btn := NewPointerButton(btnLabel, action)
	btn.Importance = importance
	btn.Icon = icon

	// Border layout: button fixed on the right, name+date fill the rest.
	return container.NewBorder(nil, nil, nil, btn,
		container.NewHBox(nameLabel, layout.NewSpacer(), dateLabel),
	)
}

// ─── Dropdown helpers ────────────────────────────────────────────────────────

// newDateTimeSelects creates five Select widgets for hour, minute, day, month
// and year, with the default set to the next minute from now.
// The option lists are rotated so the selected value appears first in the dropdown.
func newDateTimeSelects() (hour, minute, day, month, year *widget.Select) {
	next := time.Now().Add(time.Minute)

	hours := make([]string, 24)
	for i := 0; i < 24; i++ {
		hours[i] = fmt.Sprintf("%02d", i)
	}
	hours = rotateSlice(hours, next.Hour())

	minutes := make([]string, 60)
	for i := 0; i < 60; i++ {
		minutes[i] = fmt.Sprintf("%02d", i)
	}
	minutes = rotateSlice(minutes, next.Minute())

	days := make([]string, 31)
	for i := 1; i <= 31; i++ {
		days[i-1] = fmt.Sprintf("%02d", i)
	}
	days = rotateSlice(days, next.Day()-1) // days are 1-based, index is 0-based

	months := make([]string, 12)
	for i := 1; i <= 12; i++ {
		months[i-1] = fmt.Sprintf("%02d", i)
	}
	months = rotateSlice(months, int(next.Month())-1) // months are 1-based

	currentYear := next.Year()
	years := make([]string, 11) // current year + 10
	for i := 0; i < 11; i++ {
		years[i] = fmt.Sprintf("%d", currentYear+i)
	}
	// years already start at current year, no rotation needed

	hour = widget.NewSelect(hours, nil)
	hour.Selected = fmt.Sprintf("%02d", next.Hour())

	minute = widget.NewSelect(minutes, nil)
	minute.Selected = fmt.Sprintf("%02d", next.Minute())

	day = widget.NewSelect(days, nil)
	day.Selected = fmt.Sprintf("%02d", next.Day())

	month = widget.NewSelect(months, nil)
	month.Selected = fmt.Sprintf("%02d", int(next.Month()))

	year = widget.NewSelect(years, nil)
	year.Selected = fmt.Sprintf("%d", next.Year())

	return
}

// rotateSlice returns a new slice where elements starting at startIdx come first,
// followed by the elements before startIdx. This makes the dropdown show the
// current/next value at the top of the list.
func rotateSlice(s []string, startIdx int) []string {
	if len(s) == 0 || startIdx <= 0 || startIdx >= len(s) {
		return s
	}
	rotated := make([]string, len(s))
	copy(rotated, s[startIdx:])
	copy(rotated[len(s)-startIdx:], s[:startIdx])
	return rotated
}

// parseSelectFields validates and converts the dropdown selections into a time.Time.
func parseSelectFields(hour, minute, day, month, year string) (time.Time, error) {
	h, err := strconv.Atoi(strings.TrimSpace(hour))
	if err != nil || h < 0 || h > 23 {
		return time.Time{}, fmt.Errorf("Please select an hour.")
	}
	m, err := strconv.Atoi(strings.TrimSpace(minute))
	if err != nil || m < 0 || m > 59 {
		return time.Time{}, fmt.Errorf("Please select a minute.")
	}
	d, err := strconv.Atoi(strings.TrimSpace(day))
	if err != nil || d < 1 || d > 31 {
		return time.Time{}, fmt.Errorf("Please select a day.")
	}
	mo, err := strconv.Atoi(strings.TrimSpace(month))
	if err != nil || mo < 1 || mo > 12 {
		return time.Time{}, fmt.Errorf("Please select a month.")
	}
	y, err := strconv.Atoi(strings.TrimSpace(year))
	if err != nil || y < 2000 || y > 2100 {
		return time.Time{}, fmt.Errorf("Please select a year.")
	}

	t := time.Date(y, time.Month(mo), d, h, m, 0, 0, time.Local)
	return t, nil
}
