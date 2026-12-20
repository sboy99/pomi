package sound

// Sound names one of Pomi's bundled sounds.
type Sound string

// Bundled sounds.
const (
	Chime     Sound = "start-chime"
	Ping      Sound = "ping"
	Countdown Sound = "countdown"
	Paw       Sound = "paw"
)

// IsValid reports whether s is a known sound.
func (s Sound) IsValid() bool {
	switch s {
	case Chime, Ping, Countdown, Paw:
		return true
	}
	return false
}

// FileName returns the WAV file name for s, such as "ping.wav".
func (s Sound) FileName() string { return string(s) + ".wav" }
