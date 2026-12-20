package view

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

const (
	cursorUpFormat = "\x1b[%dA"
	clearLine      = "\x1b[2K"
)

// View is a bus listener that redraws the session frame in place.
type View struct {
	out   io.Writer
	style Style
	cfg   Config
	now   func() time.Time

	mu    sync.Mutex
	drawn int
}

// NewView returns a View that writes to out. now supplies the current time
// for the frame's end time and pause length.
func NewView(out io.Writer, style Style, cfg Config, now func() time.Time) *View {
	return &View{out: out, style: style, cfg: cfg, now: now}
}

// OnEvent redraws from the event's state and, when the session ends, prints
// the goodbye line below the final frame.
func (v *View) OnEvent(e machine.Event) {
	v.Render(e.State)
	if e.Kind == machine.EventSessionEnded {
		v.goodbye(e.State)
	}
}

// Render redraws the frame for state, replacing the previously drawn one.
func (v *View) Render(state machine.State) {
	v.mu.Lock()
	defer v.mu.Unlock()

	lines := frame(state, v.cfg, v.style, v.now())
	redraw := v.drawn > 0
	var b strings.Builder
	if redraw {
		fmt.Fprintf(&b, cursorUpFormat, v.drawn)
	}
	for _, line := range lines {
		if redraw {
			b.WriteString(clearLine)
		}
		b.WriteString(line + "\n")
	}
	// A write failure leaves nothing to recover; the next render redraws.
	_, _ = io.WriteString(v.out, b.String())
	v.drawn = len(lines)
}

func (v *View) goodbye(state machine.State) {
	v.mu.Lock()
	defer v.mu.Unlock()

	_, _ = fmt.Fprintf(v.out, "Pomi is going home. %d pomos done.\n", completedFocus(state))
	v.drawn = 0
}

// completedFocus counts finished focus phases: the current life's focus is
// done once the session is past it, in a break.
func completedFocus(state machine.State) int {
	if state.Phase.Kind == machine.PhaseBreak {
		return max(state.Life, 0)
	}
	return max(state.Life-1, 0)
}
