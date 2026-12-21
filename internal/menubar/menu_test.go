package menubar

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func state(status machine.Status, kind machine.PhaseKind, life, lives int, remaining time.Duration) machine.State {
	return machine.State{
		Status:    status,
		Phase:     machine.Phase{Kind: kind, Life: life},
		Life:      life,
		Lives:     lives,
		Remaining: remaining,
	}
}

var (
	quit   = menuItem{Kind: itemQuit, Label: "Quit Pomi", Enabled: true}
	about  = menuItem{Kind: itemAbout, Label: "About Pomi", Enabled: true}
	sep    = menuItem{Kind: itemSeparator}
	kitten = menuItem{Kind: itemStart, Label: "Start kitten  25 / 5", Enabled: true, Preset: machine.PresetShort}
	tiger  = menuItem{Kind: itemStart, Label: "Start tiger   50 / 10", Enabled: true, Preset: machine.PresetLong}
	loaf   = menuItem{Kind: itemLoaf, Label: "Loaf", Enabled: true}
	hop    = menuItem{Kind: itemHop, Label: "Hop", Enabled: true}
	stop   = menuItem{Kind: itemStop, Label: "Stop", Enabled: true}
)

func tail(t toggles) menuModel {
	return menuModel{
		{Kind: itemMute, Label: "Mute sounds", Enabled: true, Checked: t.Muted},
		{Kind: itemNotify, Label: "Notifications", Enabled: true, Checked: t.Notify},
		sep, about, quit,
	}
}

func join(rows menuModel, t toggles) menuModel {
	head := menuModel{{Kind: itemLabel, Label: headerLabel}, sep}
	return append(append(head, rows...), tail(t)...)
}

type menuCase struct {
	name    string
	in      machine.State
	toggles toggles
	want    menuModel
}

var menuCases = []menuCase{
	{
		name: "idle offers both starts",
		in:   machine.State{Status: machine.StatusIdle},
		want: join(menuModel{kitten, tiger, sep}, toggles{}),
	},
	{
		name: "done behaves like idle",
		in:   state(machine.StatusDone, machine.PhaseFocus, 4, 4, 0),
		want: join(menuModel{kitten, tiger, sep}, toggles{}),
	},
	{
		name:    "idle with both toggles checked",
		in:      machine.State{},
		toggles: toggles{Muted: true, Notify: true},
		want:    join(menuModel{kitten, tiger, sep}, toggles{Muted: true, Notify: true}),
	},
	{
		name:    "idle with only notifications checked",
		in:      machine.State{},
		toggles: toggles{Notify: true},
		want:    join(menuModel{kitten, tiger, sep}, toggles{Notify: true}),
	},
	{
		name: "running pomo shows label, loaf, hop and stop",
		in:   state(machine.StatusRunning, machine.PhaseFocus, 2, 4, 18*time.Minute+42*time.Second),
		want: join(menuModel{{Kind: itemLabel, Label: "Pomo 2 of 4 · 18:42"}, sep, loaf, hop, stop, sep}, toggles{}),
	},
	{
		name:    "running keeps toggles",
		in:      state(machine.StatusRunning, machine.PhaseFocus, 2, 4, time.Minute),
		toggles: toggles{Muted: true},
		want:    join(menuModel{{Kind: itemLabel, Label: "Pomo 2 of 4 · 1:00"}, sep, loaf, hop, stop, sep}, toggles{Muted: true}),
	},
	{
		name: "paused swaps loaf for wake",
		in:   state(machine.StatusPaused, machine.PhaseBreak, 1, 4, 3*time.Minute+5*time.Second),
		want: join(menuModel{
			{Kind: itemLabel, Label: "Doro 1 of 4 · 3:05"}, sep,
			{Kind: itemWake, Label: "Wake", Enabled: true}, hop, stop, sep,
		}, toggles{}),
	},
	{
		name: "last doro of last life disables hop",
		in:   state(machine.StatusRunning, machine.PhaseBreak, 4, 4, time.Minute),
		want: join(menuModel{
			{Kind: itemLabel, Label: "Doro 4 of 4 · 1:00"}, sep, loaf,
			{Kind: itemHop, Label: "Hop"}, stop, sep,
		}, toggles{}),
	},
	{
		name: "last pomo keeps hop enabled",
		in:   state(machine.StatusRunning, machine.PhaseFocus, 4, 4, time.Minute),
		want: join(menuModel{{Kind: itemLabel, Label: "Pomo 4 of 4 · 1:00"}, sep, loaf, hop, stop, sep}, toggles{}),
	},
	{
		name: "open-ended session omits total and never disables hop",
		in:   state(machine.StatusRunning, machine.PhaseBreak, 3, 0, 59*time.Second),
		want: join(menuModel{{Kind: itemLabel, Label: "Doro 3 · 0:59"}, sep, loaf, hop, stop, sep}, toggles{}),
	},
}

func TestMenuModel(t *testing.T) {
	for _, tt := range menuCases {
		t.Run(tt.name, func(t *testing.T) {
			got := newMenuModel(tt.in, tt.toggles)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d items %+v, want %d", len(got), got, len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("item %d = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestMenuModelQuitEnabledInEveryState(t *testing.T) {
	for _, st := range []machine.Status{machine.StatusIdle, machine.StatusRunning, machine.StatusPaused, machine.StatusDone} {
		m := newMenuModel(state(st, machine.PhaseFocus, 1, 4, time.Minute), toggles{})
		last := m[len(m)-1]
		if last.Kind != itemQuit || !last.Enabled {
			t.Errorf("%s: last item = %+v, want enabled quit", st, last)
		}
	}
}

func TestStartItemsAreOnlyInTheIdleMenu(t *testing.T) {
	for _, st := range []machine.Status{machine.StatusRunning, machine.StatusPaused} {
		for _, row := range newMenuModel(state(st, machine.PhaseFocus, 1, 4, time.Minute), toggles{}) {
			if row.Kind == itemStart {
				t.Errorf("%s menu has a Start row", st)
			}
		}
	}
}

func TestHeaderIsFirstAndDisabledInEveryState(t *testing.T) {
	for _, st := range []machine.Status{machine.StatusIdle, machine.StatusRunning, machine.StatusPaused, machine.StatusDone} {
		m := newMenuModel(state(st, machine.PhaseFocus, 1, 4, time.Minute), toggles{})
		if m[0].Kind != itemLabel || m[0].Label != headerLabel || m[0].Enabled || m[1].Kind != itemSeparator {
			t.Errorf("%s: top rows = %+v, %+v", st, m[0], m[1])
		}
	}
}
