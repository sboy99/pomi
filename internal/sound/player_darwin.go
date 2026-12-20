package sound

// newSystemPlayer plays sounds with afplay.
func newSystemPlayer(lib *Library, run runner) (Player, bool) {
	if _, err := lookPath("afplay"); err != nil {
		return nil, false
	}
	return commandPlayer{lib: lib, run: run, name: "afplay"}, true
}
