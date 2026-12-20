package menubar

import (
	"bytes"
	"image/png"
	"testing"
)

const (
	iconHeight1x = 18
	iconHeight2x = 36
)

func pngHeight(t *testing.T, data []byte) int {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	return img.Bounds().Dy()
}

func TestIconImageEmbedsEveryIconAtBothScales(t *testing.T) {
	icons := []Icon{IconIdle, IconFocus, IconBreak, IconPaused, IconDone}
	for _, icon := range icons {
		t.Run(string(icon), func(t *testing.T) {
			if got := pngHeight(t, iconImage(icon, false)); got != iconHeight1x {
				t.Errorf("1x height = %d, want %d", got, iconHeight1x)
			}
			if got := pngHeight(t, iconImage(icon, true)); got != iconHeight2x {
				t.Errorf("2x height = %d, want %d", got, iconHeight2x)
			}
		})
	}
}

func TestIconImageUnknownIconIsEmpty(t *testing.T) {
	if got := iconImage(Icon("nope"), false); got != nil {
		t.Errorf("iconImage(unknown) = %d bytes, want nil", len(got))
	}
}

func TestAppIconEmbedded(t *testing.T) {
	const appIconHeight = 256
	if got := pngHeight(t, appIconImage()); got != appIconHeight {
		t.Errorf("app icon height = %d, want %d", got, appIconHeight)
	}
}
