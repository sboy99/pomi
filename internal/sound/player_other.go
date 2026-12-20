//go:build !darwin && !linux

package sound

// newSystemPlayer reports that this OS has no supported system player.
func newSystemPlayer(*Library, runner) (Player, bool) { return nil, false }
