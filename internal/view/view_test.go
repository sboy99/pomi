package view

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

var viewNow = time.Date(2026, 1, 2, 22, 0, 0, 0, time.UTC)

func sessionState(kind machine.PhaseKind, life int) machine.State {
	return machine.State{
		Status:    machine.StatusRunning,
		Phase:     machine.Phase{Kind: kind, Length: 25 * time.Minute, Life: life},
		Remaining: 20 * time.Minute,
		Life:      life,
		Lives:     4,
		EndsAt:    viewNow.Add(20 * time.Minute),
	}
}

func newTestView(out *bytes.Buffer) *View {
	return NewView(out, Style{}, Config{}, func() time.Time { return viewNow })
}

func TestFirstRenderPrintsFrameWithoutCursorMovement(t *testing.T) {
	var out bytes.Buffer
	state := sessionState(machine.PhaseFocus, 1)

	newTestView(&out).Render(state)

	want := strings.Join(frame(state, Config{}, Style{}, viewNow), "\n") + "\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestSecondRenderMovesUpAndClearsEachDrawnLine(t *testing.T) {
	var out bytes.Buffer
	v := newTestView(&out)
	state := sessionState(machine.PhaseFocus, 1)
	v.Render(state)
	out.Reset()

	v.Render(state)

	got := out.String()
	prefix := fmt.Sprintf("\x1b[%dA", len(frame(state, Config{}, Style{}, viewNow)))
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("missing cursor-up prefix %q in %q", prefix, got)
	}
	if n := strings.Count(got, "\x1b[2K"); n != 3 {
		t.Fatalf("clear sequences = %d, want 3 in %q", n, got)
	}
}

func TestOnEventRedrawsFromEventState(t *testing.T) {
	var out bytes.Buffer
	v := newTestView(&out)

	v.OnEvent(machine.Event{Kind: machine.EventSecondPassed, State: sessionState(machine.PhaseBreak, 1)})

	if !strings.Contains(out.String(), "DORO") {
		t.Fatalf("expected break frame, got %q", out.String())
	}
}

func TestSessionEndPrintsGoodbyeWithCompletedFocusPhases(t *testing.T) {
	tests := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"stopped in break", sessionState(machine.PhaseBreak, 3), "Pomi is going home. 3 pomos done."},
		{"stopped mid focus", sessionState(machine.PhaseFocus, 3), "Pomi is going home. 2 pomos done."},
		{"stopped in first focus", sessionState(machine.PhaseFocus, 1), "Pomi is going home. 0 pomos done."},
		{"idle", machine.State{Status: machine.StatusIdle}, "Pomi is going home. 0 pomos done."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			v := newTestView(&out)
			v.Render(sessionState(machine.PhaseFocus, 1))
			out.Reset()

			v.OnEvent(machine.Event{Kind: machine.EventSessionEnded, State: tt.state})

			if !strings.HasSuffix(out.String(), tt.want+"\n") {
				t.Fatalf("got %q, want suffix %q", out.String(), tt.want)
			}
		})
	}
}

func TestSessionEndFinalFrameErasesPreviousFrameFirst(t *testing.T) {
	var out bytes.Buffer
	v := newTestView(&out)
	v.Render(sessionState(machine.PhaseFocus, 1))
	out.Reset()

	v.OnEvent(machine.Event{Kind: machine.EventSessionEnded, State: sessionState(machine.PhaseBreak, 1)})

	if !strings.HasPrefix(out.String(), "\x1b[3A") {
		t.Fatalf("expected cursor-up before final frame, got %q", out.String())
	}
}

func TestRenderAfterGoodbyeStartsFresh(t *testing.T) {
	var out bytes.Buffer
	v := newTestView(&out)
	v.OnEvent(machine.Event{Kind: machine.EventSessionEnded, State: sessionState(machine.PhaseBreak, 1)})
	out.Reset()

	v.Render(sessionState(machine.PhaseFocus, 1))

	if strings.Contains(out.String(), "\x1b[") && strings.HasPrefix(out.String(), "\x1b[") {
		t.Fatalf("no cursor movement expected after goodbye, got %q", out.String())
	}
}
