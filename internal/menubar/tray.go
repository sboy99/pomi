package menubar

// tray is the only seam to the real system tray. Every systray call lives
// behind it so tests drive MenuBar with a fake.
type tray interface {
	// Run blocks until Quit. It calls onReady once the tray can take
	// updates, and onClick with each clicked menu row.
	Run(onReady func(), onClick func(item menuItem)) error
	// SetTitle shows title as the text next to the timer symbol; "" shows the symbol alone.
	SetTitle(title string)
	// SetMenu replaces the click menu.
	SetMenu(menu menuModel)
	// SetLabel changes the text of the menu row at index in place, leaving
	// the menu's structure alone.
	SetLabel(index int, label string)
	// SetChecked changes the check mark of the menu row at index in place.
	SetChecked(index int, checked bool)
	// Quit makes Run return.
	Quit()
}
