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
	hintPaused  = "space wake · s skip · q quit"
	zzz         = "ᶻ ᶻ"
	bell        = "🔔"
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

// frame lays out the session view as three lines. It is pure: now is used to
// derive the end time when the state carries none and the length of a pause.
func frame(state machine.State, cfg Config, style Style, now time.Time) []string {
	mood := moodOf(state, cfg)
	cat := face(mood)
	timeText, timeWidth := timeCell(state, style, mood)

	return []string{
		cat[0] + padded(header(state, style), columnWidth) + lives(state, cfg, style),
		cat[1] + style.Paint(timeColor(mood), timeText) +
			strings.Repeat(" ", max(columnWidth-timeWidth, 0)) + rightText(state, mood, now),
		cat[2] + plainSeparators(hintFor(mood), style),
	}
}

// moodOf classifies the state for face, colour and wording.
func moodOf(state machine.State, cfg Config) mood {
	switch {
	case state.Status == machine.StatusPaused:
		return moodPaused
	case cfg.Warn > 0 && state.Remaining <= cfg.Warn:
		return moodWarning
	case state.Phase.Kind == machine.PhaseBreak:
		return moodBreak
	}
	return moodFocus
}

func timeColor(m mood) string {
	switch m {
	case moodBreak:
		return ColorCyan
	case moodPaused:
		return ColorGrey
	case moodWarning:
		return ColorYellow
	}
	return ColorPink
}

func hintFor(m mood) string {
	if m == moodPaused {
		return hintPaused
	}
	return hintText
}

// timeCell returns the plain time text and its display width (the bell emoji
// is two columns wide but one rune).
func timeCell(state machine.State, style Style, m mood) (string, int) {
	text := formatRemaining(state.Remaining) + " left"
	switch m {
	case moodPaused:
		text += ", frozen"
	case moodWarning:
		return warningText(text, state.Remaining, style)
	}
	return text, utf8.RuneCountInString(text)
}

func warningText(text string, remaining time.Duration, style Style) (string, int) {
	seconds := int((remaining + time.Second - 1) / time.Second)
	if !style.Unicode {
		text += fmt.Sprintf(" %ds", seconds)
		return text, utf8.RuneCountInString(text)
	}
	text += fmt.Sprintf(" %s %ds", bell, seconds)
	return text, utf8.RuneCountInString(text) + 1
}

// rightText is the right-hand column on the time line.
func rightText(state machine.State, m mood, now time.Time) string {
	if m == moodPaused {
		return fmt.Sprintf("paused %d min", int(max(now.Sub(state.PausedAt), 0)/time.Minute))
	}
	if state.Phase.Kind == machine.PhaseBreak {
		return "back at " + endTime(state, now).Format("3:04 PM")
	}
	return "done at " + endTime(state, now).Format("3:04 PM")
}

func header(state machine.State, style Style) string {
	switch {
	case state.Status == machine.StatusPaused:
		return plainSeparators("LOAFING · paused", style)
	case state.Phase.Kind == machine.PhaseBreak:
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
