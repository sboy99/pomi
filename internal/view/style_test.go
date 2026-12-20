package view

import (
	"os"
	"testing"
)

func openDevNull(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func openRegularFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func cleanEnv(t *testing.T) {
	t.Helper()
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "en_US.UTF-8")
}

// openCharDevice opens a character device that is not /dev/null, standing in
// for a terminal (tests cannot allocate a pty).
func openCharDevice(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Open("/dev/zero")
	if err != nil {
		t.Skipf("no /dev/zero: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func TestDetectStyleColorOnForCharacterDevice(t *testing.T) {
	cleanEnv(t)
	if got := DetectStyle(openCharDevice(t)); !got.Color {
		t.Fatalf("Color = false, want true")
	}
}

func TestDetectStyleColorOffForDevNull(t *testing.T) {
	cleanEnv(t)
	if got := DetectStyle(openDevNull(t)); got.Color {
		t.Fatalf("Color = true for /dev/null, want false")
	}
}

func TestDetectStyleColorOffForNoColor(t *testing.T) {
	cleanEnv(t)
	t.Setenv("NO_COLOR", "1")
	if got := DetectStyle(openDevNull(t)); got.Color {
		t.Fatalf("Color = true, want false")
	}
}

func TestDetectStyleColorOffForDumbTerm(t *testing.T) {
	cleanEnv(t)
	t.Setenv("TERM", "dumb")
	if got := DetectStyle(openDevNull(t)); got.Color {
		t.Fatalf("Color = true, want false")
	}
}

func TestDetectStyleColorOffForNonTerminal(t *testing.T) {
	cleanEnv(t)
	if got := DetectStyle(openRegularFile(t)); got.Color {
		t.Fatalf("Color = true, want false")
	}
}

func TestDetectStyleColorOffForNilFile(t *testing.T) {
	cleanEnv(t)
	if got := DetectStyle(nil); got.Color {
		t.Fatalf("Color = true, want false")
	}
}

func TestDetectStyleUnicode(t *testing.T) {
	tests := []struct {
		name  string
		lang  string
		lcAll string
		want  bool
	}{
		{"utf-8 LANG", "en_US.UTF-8", "", true},
		{"utf8 spelling", "en_US.utf8", "", true},
		{"latin1 LANG", "en_US.ISO-8859-1", "", false},
		{"unset", "", "", false},
		{"C locale", "C", "", false},
		{"LC_ALL overrides LANG to ascii", "en_US.UTF-8", "C", false},
		{"LC_ALL overrides LANG to utf-8", "C", "en_US.UTF-8", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanEnv(t)
			t.Setenv("LANG", tt.lang)
			t.Setenv("LC_ALL", tt.lcAll)
			if got := DetectStyle(openDevNull(t)); got.Unicode != tt.want {
				t.Fatalf("Unicode = %v, want %v", got.Unicode, tt.want)
			}
		})
	}
}

func TestPaint(t *testing.T) {
	on := Style{Color: true}
	off := Style{}
	if got, want := on.Paint(ColorPink, "18:42"), "\x1b[38;5;211m18:42\x1b[0m"; got != want {
		t.Fatalf("Paint with colour = %q, want %q", got, want)
	}
	if got, want := off.Paint(ColorPink, "18:42"), "18:42"; got != want {
		t.Fatalf("Paint without colour = %q, want %q", got, want)
	}
}
