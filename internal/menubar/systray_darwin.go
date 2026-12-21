//go:build darwin

package menubar

import (
	"log/slog"
	"sync"

	"fyne.io/systray"
)

// Available reports whether this platform has a menu bar.
func Available() bool { return true }

// newTray returns the macOS menu bar tray.
func newTray() tray { return &systrayTray{} }

// systrayTray is the real tray over fyne.io/systray.
type systrayTray struct {
	fallbackOnce sync.Once // logs the plain-title fallback once
	styleOnce    sync.Once // logs a failed menu styling once
	mu           sync.Mutex
	onClick      func(item menuItem)
	stop         chan struct{}       // closed when the current menu is replaced
	items        []*systray.MenuItem // one per row of the current menu; nil for separators
	labels       []string            // row text, "" for separators
	checked      []bool              // row check marks
}

// Run blocks on the calling thread until Quit.
func (t *systrayTray) Run(onReady func(), onClick func(item menuItem)) error {
	t.mu.Lock()
	t.onClick = onClick
	t.mu.Unlock()
	pinNextToBattery()
	systray.Run(onReady, func() {})
	return nil
}

// SetTitle shows the timer symbol and title in the system font with monospaced
// digits. If that fails it falls back to a plain title and logs once.
func (t *systrayTray) SetTitle(title string) {
	if setStatusTitle(title) {
		return
	}
	t.fallbackOnce.Do(func() {
		slog.Default().Error("menubar: attributed title failed, using plain title")
	})
	systray.SetTitle(title)
}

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
	t.labels = make([]string, len(menu))
	t.checked = make([]bool, len(menu))
	for i, row := range menu {
		t.items = append(t.items, t.addRow(row, t.stop))
		if row.Kind != itemSeparator {
			t.labels[i], t.checked[i] = row.Label, row.Checked
		}
	}
	t.styleMenu()
}

// styleMenu applies the width and right-hand check marks, logging once if the
// native menu cannot be reached. Caller holds mu.
func (t *systrayTray) styleMenu() {
	if styleMenu(t.labels, t.checked) {
		return
	}
	t.styleOnce.Do(func() {
		slog.Default().Error("menubar: menu styling failed, using stock menu")
	})
}

// SetLabel changes the text of row index without rebuilding the menu.
func (t *systrayTray) SetLabel(index int, label string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if index < 0 || index >= len(t.items) || t.items[index] == nil {
		return
	}
	t.items[index].SetTitle(label)
	t.labels[index] = label
	t.styleMenu()
}

// SetChecked changes the check mark of row index without rebuilding the menu.
func (t *systrayTray) SetChecked(index int, checked bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if index < 0 || index >= len(t.items) || t.items[index] == nil {
		return
	}
	t.checked[index] = checked
	if checked {
		t.items[index].Check()
	} else {
		t.items[index].Uncheck()
	}
	t.styleMenu()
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
