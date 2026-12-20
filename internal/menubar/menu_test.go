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

type menuCase struct {
	name string
	in   machine.State
	want menuModel
}

var (
	quit = menuItem{Kind: itemQuit, Label: "Quit Pomi", Enabled: true}
	sep  = menuItem{Kind: itemSeparator}
)

var menuCases = []menuCase{
	{
		name: "idle offers start and quit",
		in:   machine.State{Status: machine.StatusIdle},
		want: menuModel{{Kind: itemStart, Label: "Start", Enabled: true}, sep, quit},
	},
	{
		name: "done behaves like idle",
		in:   state(machine.StatusDone, machine.PhaseFocus, 4, 4, 0),
		want: menuModel{{Kind: itemStart, Label: "Start", Enabled: true}, sep, quit},
	},
	{
		name: "running pomo shows label, loaf and hop",
		in:   state(machine.StatusRunning, machine.PhaseFocus, 2, 4, 18*time.Minute+42*time.Second),
		want: menuModel{
			{Kind: itemLabel, Label: "Pomo 2 of 4 · 18:42"}, sep,
			{Kind: itemLoaf, Label: "Loaf", Enabled: true},
			{Kind: itemHop, Label: "Hop", Enabled: true},
			sep, quit,
		},
	},
	{
		name: "paused swaps loaf for wake",
		in:   state(machine.StatusPaused, machine.PhaseBreak, 1, 4, 3*time.Minute+5*time.Second),
		want: menuModel{
			{Kind: itemLabel, Label: "Doro 1 of 4 · 3:05"}, sep,
			{Kind: itemWake, Label: "Wake", Enabled: true},
			{Kind: itemHop, Label: "Hop", Enabled: true},
			sep, quit,
		},
	},
	{
		name: "last doro of last life disables hop",
		in:   state(machine.StatusRunning, machine.PhaseBreak, 4, 4, time.Minute),
		want: menuModel{
			{Kind: itemLabel, Label: "Doro 4 of 4 · 1:00"}, sep,
			{Kind: itemLoaf, Label: "Loaf", Enabled: true},
			{Kind: itemHop, Label: "Hop"},
			sep, quit,
		},
	},
	{
		name: "last pomo keeps hop enabled",
		in:   state(machine.StatusRunning, machine.PhaseFocus, 4, 4, time.Minute),
		want: menuModel{
			{Kind: itemLabel, Label: "Pomo 4 of 4 · 1:00"}, sep,
			{Kind: itemLoaf, Label: "Loaf", Enabled: true},
			{Kind: itemHop, Label: "Hop", Enabled: true},
			sep, quit,
		},
	},
	{
		name: "open-ended session omits total and never disables hop",
		in:   state(machine.StatusRunning, machine.PhaseBreak, 3, 0, 59*time.Second),
		want: menuModel{
			{Kind: itemLabel, Label: "Doro 3 · 0:59"}, sep,
			{Kind: itemLoaf, Label: "Loaf", Enabled: true},
			{Kind: itemHop, Label: "Hop", Enabled: true},
			sep, quit,
		},
	},
}

func TestMenuModel(t *testing.T) {
	for _, tt := range menuCases {
		t.Run(tt.name, func(t *testing.T) {
			got := newMenuModel(tt.in)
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
		m := newMenuModel(state(st, machine.PhaseFocus, 1, 4, time.Minute))
		last := m[len(m)-1]
		if last.Kind != itemQuit || !last.Enabled {
			t.Errorf("%s: last item = %+v, want enabled quit", st, last)
		}
	}
}
