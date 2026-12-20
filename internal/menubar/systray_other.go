//go:build !darwin

package menubar

import "errors"

// errNoTray is returned by Run when the platform has no menu bar.
var errNoTray = errors.New("menubar: no tray on this platform")

// Available reports whether this platform has a menu bar.
func Available() bool { return false }

// newTray returns the platform tray: none here.
func newTray() tray { return unavailableTray{} }

// unavailableTray is the tray used until a platform provides one.
type unavailableTray struct{}

func (unavailableTray) Run(func(), func(itemKind)) error { return errNoTray }
func (unavailableTray) SetIcon(Icon)                     {}
func (unavailableTray) SetTitle(string)                  {}
func (unavailableTray) SetMenu(menuModel)                {}
func (unavailableTray) SetLabel(int, string)             {}
func (unavailableTray) Quit()                            {}
