//go:build darwin

package menubar

import (
	"sync"

	"fyne.io/systray"
)

// Available reports whether this platform has a menu bar.
func Available() bool { return true }

// newTray returns the macOS menu bar tray.
func newTray() tray { return &systrayTray{} }

// systrayTray is the real tray over fyne.io/systray.
type systrayTray struct {
	mu      sync.Mutex
	onClick func(kind itemKind)
	stop    chan struct{} // closed when the current menu is replaced
}

// Run blocks on the calling thread until Quit.
func (t *systrayTray) Run(onReady func(), onClick func(kind itemKind)) error {
	t.mu.Lock()
	t.onClick = onClick
	t.mu.Unlock()
	systray.Run(onReady, func() {})
	return nil
}

func (t *systrayTray) SetIcon(icon Icon) {
	if data := iconImage(icon, true); data != nil {
		systray.SetIcon(data)
	}
}

func (t *systrayTray) SetTitle(title string) { systray.SetTitle(title) }

func (t *systrayTray) Quit() { systray.Quit() }

// SetMenu rebuilds the menu from menu.
func (t *systrayTray) SetMenu(menu menuModel) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop != nil {
		close(t.stop)
	}
	t.stop = make(chan struct{})
	systray.ResetMenu()
	for _, row := range menu {
		t.addRow(row, t.stop)
	}
}

// addRow adds one row. Caller holds mu.
func (t *systrayTray) addRow(row menuItem, stop <-chan struct{}) {
	if row.Kind == itemSeparator {
		systray.AddSeparator()
		return
	}
	item := systray.AddMenuItem(row.Label, "")
	if !row.Enabled || row.Kind == itemLabel {
		item.Disable()
		return
	}
	onClick, kind := t.onClick, row.Kind
	go func() {
		for {
			select {
			case <-item.ClickedCh:
				onClick(kind)
			case <-stop:
				return
			}
		}
	}()
}
