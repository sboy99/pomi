package menubar

import (
	"fmt"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// itemKind says what a menu item is or does.
type itemKind int

// Item kinds.
const (
	itemLabel itemKind = iota
	itemSeparator
	itemStart
	itemLoaf
	itemWake
	itemHop
	itemQuit
)

// menuItem is one row of the click menu.
type menuItem struct {
	Kind    itemKind
	Label   string
	Enabled bool
}

// menuModel is the ordered list of rows for a session state.
type menuModel []menuItem

var (
	separatorItem = menuItem{Kind: itemSeparator}
	quitItem      = menuItem{Kind: itemQuit, Label: "Quit Pomi", Enabled: true}
)

// newMenuModel returns the menu to show for s.
func newMenuModel(s machine.State) menuModel {
	if s.Status != machine.StatusRunning && s.Status != machine.StatusPaused {
		return menuModel{
			{Kind: itemStart, Label: "Start", Enabled: true},
			separatorItem,
			quitItem,
		}
	}
	toggle := menuItem{Kind: itemLoaf, Label: "Loaf", Enabled: true}
	if s.Status == machine.StatusPaused {
		toggle = menuItem{Kind: itemWake, Label: "Wake", Enabled: true}
	}
	return menuModel{
		{Kind: itemLabel, Label: progressLabel(s)},
		separatorItem,
		toggle,
		{Kind: itemHop, Label: "Hop", Enabled: !isLastPhase(s)},
		separatorItem,
		quitItem,
	}
}

// isLastPhase reports whether s is the final break of the final life.
func isLastPhase(s machine.State) bool {
	return s.Lives > 0 && s.Life >= s.Lives && s.Phase.Kind == machine.PhaseBreak
}

// progressLabel renders like "Pomo 2 of 4 · 18:42".
func progressLabel(s machine.State) string {
	name := "Pomo"
	if s.Phase.Kind == machine.PhaseBreak {
		name = "Doro"
	}
	life := fmt.Sprintf("%d", s.Life)
	if s.Lives > 0 {
		life = fmt.Sprintf("%d of %d", s.Life, s.Lives)
	}
	return fmt.Sprintf("%s %s · %s", name, life, menuClock(s.Remaining))
}

// menuClock formats d as m:ss, rounding up to whole seconds.
func menuClock(d time.Duration) string {
	secs := int((d + time.Second - 1) / time.Second)
	secs = max(secs, 0)
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
