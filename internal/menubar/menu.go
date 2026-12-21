package menubar

import (
	"fmt"

	"github.com/sboy99/pomi/internal/config"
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
	itemStop
	itemMute
	itemNotify
	itemAbout
	itemQuit
)

// menuItem is one row of the click menu.
type menuItem struct {
	Kind    itemKind
	Label   string
	Enabled bool
	Checked bool
	// Preset is the preset a Start row begins; zero for every other row.
	Preset machine.Preset
}

// menuModel is the ordered list of rows for a session state.
type menuModel []menuItem

// toggles holds the run-time switches the menu shows with a check mark.
type toggles struct {
	Muted  bool
	Notify bool
}

// headerLabel is the disabled first row of every menu.
const headerLabel = "Pomi is live, Pomi is listening to it."

var (
	headerItem    = menuItem{Kind: itemLabel, Label: headerLabel}
	separatorItem = menuItem{Kind: itemSeparator}
	aboutItem     = menuItem{Kind: itemAbout, Label: "About Pomi", Enabled: true}
	quitItem      = menuItem{Kind: itemQuit, Label: "Quit Pomi", Enabled: true}
)

// newMenuModel returns the menu to show for s with the toggles' check marks.
func newMenuModel(s machine.State, t toggles) menuModel {
	return append(menuModel{headerItem, separatorItem}, newBodyModel(s, t)...)
}

// newBodyModel returns the rows below the header.
func newBodyModel(s machine.State, t toggles) menuModel {
	tail := menuModel{
		{Kind: itemMute, Label: "Mute sounds", Enabled: true, Checked: t.Muted},
		{Kind: itemNotify, Label: "Notifications", Enabled: true, Checked: t.Notify},
		separatorItem,
		aboutItem,
		quitItem,
	}
	if s.Status != machine.StatusRunning && s.Status != machine.StatusPaused {
		head := menuModel{startItem(config.MoodKitten), startItem(config.MoodTiger), separatorItem}
		return append(head, tail...)
	}
	toggle := menuItem{Kind: itemLoaf, Label: "Loaf", Enabled: true}
	if s.Status == machine.StatusPaused {
		toggle = menuItem{Kind: itemWake, Label: "Wake", Enabled: true}
	}
	head := menuModel{
		{Kind: itemLabel, Label: progressLabel(s)},
		separatorItem,
		toggle,
		{Kind: itemHop, Label: "Hop", Enabled: !isLastPhase(s)},
		{Kind: itemStop, Label: "Stop", Enabled: true},
		separatorItem,
	}
	return append(head, tail...)
}

// startItem builds the Start row for a mood; its label comes from the mood's
// configured preset so it never drifts from the real lengths.
func startItem(m config.Mood) menuItem {
	p := m.Preset()
	return menuItem{
		Kind:    itemStart,
		Label:   fmt.Sprintf("Start %-6s  %d / %d", m, int(p.Focus.Minutes()), int(p.Break.Minutes())),
		Enabled: true,
		Preset:  p,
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
	return fmt.Sprintf("%s %s · %s", name, life, formatRemaining(s.Remaining))
}
