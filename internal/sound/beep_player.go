package sound

import "io"

// terminalBell is the ASCII BEL character, which terminals render as a beep.
const terminalBell = "\a"

// beepPlayer rings the terminal bell and ignores which sound was requested.
type beepPlayer struct{ w io.Writer }

// Play writes the terminal bell to the player's writer regardless of s.
func (p beepPlayer) Play(Sound) error {
	_, err := io.WriteString(p.w, terminalBell)
	return err
}
