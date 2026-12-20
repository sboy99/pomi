package sound

// aplayQuietFlag suppresses aplay's status output.
const aplayQuietFlag = "-q"

// newSystemPlayer plays sounds with paplay, else aplay.
func newSystemPlayer(lib *Library, run runner) (Player, bool) {
	if _, err := lookPath("paplay"); err == nil {
		return commandPlayer{lib: lib, run: run, name: "paplay"}, true
	}
	if _, err := lookPath("aplay"); err == nil {
		return commandPlayer{lib: lib, run: run, name: "aplay", args: []string{aplayQuietFlag}}, true
	}
	return nil, false
}
