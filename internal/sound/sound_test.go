package sound

import "testing"

func TestSoundIsValidAndFileName(t *testing.T) {
	tests := []struct {
		sound Sound
		file  string
	}{
		{Chime, "start-chime.wav"},
		{Ping, "ping.wav"},
		{Countdown, "countdown.wav"},
		{Paw, "paw.wav"},
	}
	for _, tc := range tests {
		t.Run(string(tc.sound), func(t *testing.T) {
			if !tc.sound.IsValid() {
				t.Errorf("IsValid() = false, want true")
			}
			if got := tc.sound.FileName(); got != tc.file {
				t.Errorf("FileName() = %q, want %q", got, tc.file)
			}
		})
	}
}

func TestSoundRejectsUnknownValues(t *testing.T) {
	for _, s := range []Sound{"", "bogus", "../ping"} {
		if s.IsValid() {
			t.Errorf("Sound(%q).IsValid() = true, want false", s)
		}
	}
}
