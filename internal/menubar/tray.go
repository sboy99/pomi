package menubar

import "errors"

// errNoTray is returned by Run when the platform has no menu bar.
var errNoTray = errors.New("menubar: no tray on this platform")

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
	// Quit makes Run return.
	Quit()
}

// unavailableTray is the tray used until a platform provides one.
type unavailableTray struct{}

func (unavailableTray) Run(func(), func(itemKind)) error { return errNoTray }
func (unavailableTray) SetIcon(Icon)                     {}
func (unavailableTray) SetTitle(string)                  {}
func (unavailableTray) SetMenu(menuModel)                {}
func (unavailableTray) Quit()                            {}

// newTray returns the platform tray.
func newTray() tray { return unavailableTray{} }
