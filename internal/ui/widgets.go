package ui

import (
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// PointerButton is a Button that shows a pointer (hand) cursor on hover.
type PointerButton struct {
	widget.Button
}

// NewPointerButton creates a button that displays a pointer cursor when hovered.
func NewPointerButton(label string, tapped func()) *PointerButton {
	b := &PointerButton{}
	b.Text = label
	b.OnTapped = tapped
	b.ExtendBaseWidget(b)
	return b
}

// Cursor returns the pointer cursor so the OS shows a hand when hovering.
func (b *PointerButton) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}
