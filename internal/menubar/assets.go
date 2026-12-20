package menubar

import "embed"

// appIconHeight is the pixel height of the embedded app icon.
const appIconHeight = 256

//go:embed assets/*.png
var assetFiles embed.FS

// iconImage returns the PNG for icon: 18 px high, or 36 px high when retina.
// It returns nil for an unknown icon.
func iconImage(icon Icon, retina bool) []byte {
	if !icon.IsValid() {
		return nil
	}
	name := "assets/" + string(icon)
	if retina {
		name += "@2x"
	}
	return readAsset(name + ".png")
}

// appIconImage returns the app icon PNG.
func appIconImage() []byte {
	return readAsset("assets/app-icon.png")
}

func readAsset(name string) []byte {
	data, err := assetFiles.ReadFile(name)
	if err != nil {
		return nil
	}
	return data
}
