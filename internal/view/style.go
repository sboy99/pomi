package view

import (
	"os"
	"strings"
)

// Colour codes are 256-colour SGR foreground parameters.
const (
	ColorPink   = "38;5;211"
	ColorCyan   = "38;5;80"
	ColorYellow = "38;5;220"
	ColorGrey   = "38;5;245"

	ansiReset = "\x1b[0m"
	dumbTerm  = "dumb"
)

// Style records which output features the destination supports.
// It is a value type; the zero value is plain ASCII with no colour.
type Style struct {
	Color   bool
	Unicode bool
}

// DetectStyle inspects the environment and out to decide what output the
// terminal can take. A terminal is approximated as a character device other
// than the null device; other character devices (for example /dev/zero) are
// not told apart without an isatty ioctl, which would need golang.org/x/term.
// Colour is off for NO_COLOR, TERM=dumb or when out is not
// a terminal; Unicode is off unless LC_ALL (or LANG when LC_ALL is empty)
// names a UTF-8 locale.
func DetectStyle(out *os.File) Style {
	return Style{
		Color:   colorSupported(out),
		Unicode: unicodeSupported(),
	}
}

// Paint wraps text in the given SGR colour code, or returns it untouched when
// colour is off.
func (s Style) Paint(code, text string) string {
	if !s.Color {
		return text
	}
	return "\x1b[" + code + "m" + text + ansiReset
}

func colorSupported(out *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == dumbTerm {
		return false
	}
	return isTerminal(out)
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	devNull, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, devNull)
}

func unicodeSupported() bool {
	locale := os.Getenv("LC_ALL")
	if locale == "" {
		locale = os.Getenv("LANG")
	}
	locale = strings.ToLower(locale)
	return strings.Contains(locale, "utf-8") || strings.Contains(locale, "utf8")
}
