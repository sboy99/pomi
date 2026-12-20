package view

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sboy99/pomi/internal/machine"
)

const (
	columnWidth = 24
	hintText    = "space loaf · s skip · q quit"
	zzz         = "ᶻ ᶻ"
	secondsPerH = 3600
	secondsPerM = 60
)

// Config holds the display settings the frame needs.
type Config struct {
	// Mood is the display name of the configured mood, shown after the lives.
	Mood string
	// Warn is how long before the end the whiskers warning begins.
	Warn time.Duration
}

// frame lays out the running-session view as three lines. It is pure: now is
// only used to derive the end time when the state carries none.
func frame(state machine.State, cfg Config, style Style, now time.Time) []string {
	kind := state.Phase.Kind
	cat := face(kind)
	hint := plainSeparators(hintText, style)

	timeText, timeColor := "left", ColorPink
	endLabel := "done at "
	if kind == machine.PhaseBreak {
		timeColor, endLabel = ColorCyan, "back at "
	}
	left := formatRemaining(state.Remaining) + " " + timeText

	return []string{
		cat[0] + padded(header(kind, style), columnWidth) + lives(state, cfg, style),
		cat[1] + style.Paint(timeColor, left) + strings.Repeat(" ", columnWidth-utf8.RuneCountInString(left)) +
			endLabel + endTime(state, now).Format("3:04 PM"),
		cat[2] + hint,
	}
}

func header(kind machine.PhaseKind, style Style) string {
	if kind == machine.PhaseBreak {
		text := plainSeparators("DORO · napping", style)
		if style.Unicode {
			text += " " + zzz
		}
		return text
	}
	return plainSeparators("POMO · hunting", style)
}

func lives(state machine.State, cfg Config, style Style) string {
	text := fmt.Sprintf("life %d", state.Life)
	switch {
	case state.Lives > 0 && style.Unicode:
		text = "life " + dots(state.Life, state.Lives)
	case state.Lives > 0:
		text = fmt.Sprintf("life %d/%d", state.Life, state.Lives)
	}
	if cfg.Mood != "" {
		text += plainSeparators(" · ", style) + cfg.Mood
	}
	return text
}

func dots(filled, total int) string {
	filled = max(0, min(filled, total))
	return strings.Repeat("●", filled) + strings.Repeat("○", total-filled)
}

func endTime(state machine.State, now time.Time) time.Time {
	if !state.EndsAt.IsZero() {
		return state.EndsAt
	}
	return now.Add(state.Remaining)
}

// formatRemaining renders d as mm:ss, or h:mm:ss from an hour up, rounding
// partial seconds up so the display never shows 00:00 early.
func formatRemaining(d time.Duration) string {
	total := int((d + time.Second - 1) / time.Second)
	total = max(total, 0)
	h, m, s := total/secondsPerH, total%secondsPerH/secondsPerM, total%secondsPerM
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// plainSeparators swaps the middle dot for a hyphen when Unicode is off.
func plainSeparators(text string, style Style) string {
	if style.Unicode {
		return text
	}
	return strings.ReplaceAll(text, "·", "-")
}

func padded(text string, width int) string {
	gap := width - utf8.RuneCountInString(text)
	return text + strings.Repeat(" ", max(gap, 0))
}
