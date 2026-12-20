package sound

import (
	"errors"
	"slices"
	"testing"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

type recordingPlayer struct {
	played []Sound
	err    error
}

func (p *recordingPlayer) Play(s Sound) error {
	p.played = append(p.played, s)
	return p.err
}

func cue(k machine.CueKind) machine.Event {
	return machine.Event{Kind: machine.EventCueFired, Cue: k}
}

func phaseStarted(k machine.PhaseKind) machine.Event {
	return machine.Event{
		Kind:  machine.EventPhaseStarted,
		State: machine.State{Phase: machine.Phase{Kind: k}},
	}
}

func TestBellPlaysOneRoundInOrder(t *testing.T) {
	p := &recordingPlayer{}
	bell := NewBell(p, BellOptions{})

	events := []machine.Event{phaseStarted(machine.PhaseFocus), cue(machine.CueStart)}
	events = append(events,
		cue(machine.CueWarn), cue(machine.CueCountdown), cue(machine.CueEnd),
		phaseStarted(machine.PhaseBreak), cue(machine.CueWarn), cue(machine.CueCountdown),
		cue(machine.CueEnd), machine.Event{Kind: machine.EventSessionEnded},
	)
	for _, e := range events {
		bell.OnEvent(e)
	}

	want := []Sound{Chime}
	want = append(want, Ping, Countdown, Ping, Ping, Countdown, Ping)
	if !slices.Equal(p.played, want) {
		t.Errorf("played %v, want %v", p.played, want)
	}
}

func TestSoundForMapsEveryEvent(t *testing.T) {
	tests := []struct {
		name  string
		event machine.Event
		want  Sound
		ok    bool
	}{
		{"start cue", cue(machine.CueStart), Chime, true},
		{"warn cue", cue(machine.CueWarn), Ping, true},
		{"countdown cue", cue(machine.CueCountdown), Countdown, true},
		{"end cue", cue(machine.CueEnd), "", false},
		{"break phase start", phaseStarted(machine.PhaseBreak), Ping, true},
		{"focus phase start", phaseStarted(machine.PhaseFocus), "", false},
		{"session end", machine.Event{Kind: machine.EventSessionEnded}, Ping, true},
		{"paused", machine.Event{Kind: machine.EventPaused}, "", false},
		{"resumed", machine.Event{Kind: machine.EventResumed}, "", false},
		{"skipped", machine.Event{Kind: machine.EventSkipped}, "", false},
		{"second passed", machine.Event{Kind: machine.EventSecondPassed}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := soundFor(tc.event)
			if got != tc.want || ok != tc.ok {
				t.Errorf("soundFor() = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestBellHushPlaysNothing(t *testing.T) {
	p := &recordingPlayer{}
	bell := NewBell(p, BellOptions{Hush: true})

	bell.OnEvent(cue(machine.CueStart))
	bell.OnEvent(machine.Event{Kind: machine.EventSessionEnded})

	if len(p.played) != 0 {
		t.Errorf("played %v, want nothing", p.played)
	}
}

func TestBellReportsPlayerErrorToOnError(t *testing.T) {
	boom := errors.New("no audio device")
	var got []error
	bell := NewBell(&recordingPlayer{err: boom}, BellOptions{OnError: func(err error) { got = append(got, err) }})

	bell.OnEvent(cue(machine.CueStart))

	if len(got) != 1 || !errors.Is(got[0], boom) {
		t.Errorf("OnError got %v, want [%v]", got, boom)
	}
}

func TestBellToleratesNilOnError(_ *testing.T) {
	bell := NewBell(&recordingPlayer{err: errors.New("boom")}, BellOptions{})

	bell.OnEvent(cue(machine.CueStart)) // must not panic
}

func TestBellSwitchOffIsSilent(t *testing.T) {
	p := &recordingPlayer{}
	sw := config.NewSwitch(false)
	bell := NewBell(p, BellOptions{Switch: sw})

	bell.OnEvent(cue(machine.CueWarn))
	if len(p.played) != 0 {
		t.Fatalf("played %v with the switch off", p.played)
	}
	sw.Set(true)
	bell.OnEvent(cue(machine.CueWarn))
	if !slices.Equal(p.played, []Sound{Ping}) {
		t.Errorf("played %v after turning the switch on, want [Ping]", p.played)
	}
}

func TestBellSwitchOnPlaysAsBefore(t *testing.T) {
	p := &recordingPlayer{}
	NewBell(p, BellOptions{Switch: config.NewSwitch(true)}).OnEvent(cue(machine.CueStart))
	if !slices.Equal(p.played, []Sound{Chime}) {
		t.Errorf("played %v, want [Chime]", p.played)
	}
}
