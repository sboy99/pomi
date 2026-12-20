package menubar

// tray is the only seam to the real system tray. Every systray call lives
// behind it so tests drive MenuBar with a fake.
type tray interface {
	// Run blocks until Quit. It calls onReady once the tray can take
	// updates, and onClick with the kind of each clicked menu item.
	Run(onReady func(), onClick func(kind itemKind)) error
	// SetIcon shows icon.
	SetIcon(icon Icon)
	// SetTitle shows title next to the icon.
	SetTitle(title string)
	// SetMenu replaces the click menu.
	SetMenu(menu menuModel)
	// SetLabel changes the text of the menu row at index in place, leaving
	// the menu's structure alone.
	SetLabel(index int, label string)
	// Quit makes Run return.
	Quit()
}
