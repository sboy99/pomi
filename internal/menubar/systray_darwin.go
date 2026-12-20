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
	onClick func(item menuItem)
	stop    chan struct{}       // closed when the current menu is replaced
	items   []*systray.MenuItem // one per row of the current menu; nil for separators
}

// Run blocks on the calling thread until Quit.
func (t *systrayTray) Run(onReady func(), onClick func(item menuItem)) error {
	t.mu.Lock()
	t.onClick = onClick
	t.mu.Unlock()
	systray.Run(onReady, func() {})
	return nil
}

// SetTitle sets the text only; the item gets no image.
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
	t.items = make([]*systray.MenuItem, 0, len(menu))
	for _, row := range menu {
		t.items = append(t.items, t.addRow(row, t.stop))
	}
}

// SetLabel changes the text of row index without rebuilding the menu.
func (t *systrayTray) SetLabel(index int, label string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if index < 0 || index >= len(t.items) || t.items[index] == nil {
		return
	}
	t.items[index].SetTitle(label)
}

// SetChecked changes the check mark of row index without rebuilding the menu.
func (t *systrayTray) SetChecked(index int, checked bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if index < 0 || index >= len(t.items) || t.items[index] == nil {
		return
	}
	if checked {
		t.items[index].Check()
	} else {
		t.items[index].Uncheck()
	}
}

// addRow adds one row and returns its item, nil for a separator. Caller holds mu.
func (t *systrayTray) addRow(row menuItem, stop <-chan struct{}) *systray.MenuItem {
	if row.Kind == itemSeparator {
		systray.AddSeparator()
		return nil
	}
	item := systray.AddMenuItem(row.Label, "")
	if row.Checked {
		item.Check()
	}
	if !row.Enabled || row.Kind == itemLabel {
		item.Disable()
		return item
	}
	onClick := t.onClick
	go func() {
		for {
			select {
			case <-item.ClickedCh:
				onClick(row)
			case <-stop:
				return
			}
		}
	}()
	return item
}
