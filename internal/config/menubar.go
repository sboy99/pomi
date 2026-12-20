package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Names of the environment variables the menu bar settings read.
const (
	// EnvMenuBar turns the menu bar on (1, true) or off (0, false), over the file.
	EnvMenuBar = "POMI_MENUBAR"
	// EnvConfig overrides the config file path.
	EnvConfig = "POMI_CONFIG"
)

// Bounds of the menu bar title width, in characters.
const (
	minMenuBarWidth = 6
	maxMenuBarWidth = 20
)

// MenuBar holds the [menubar] settings, read once at daemon start.
type MenuBar struct {
	// Enabled shows the menu bar at all.
	Enabled bool
	// MinWidth is the minimum title width in characters, 6 to 20.
	MinWidth int
	// ShowTime shows the countdown; false shows the face only.
	ShowTime bool
	// WarnFace swaps in the warning face in the last Warn of a phase.
	WarnFace bool
}

// DefaultMenuBar returns the settings a missing config file means.
func DefaultMenuBar() MenuBar {
	return MenuBar{Enabled: true, MinWidth: 10, ShowTime: true, WarnFace: true}
}

// menuBarFile is the on-disk shape; pointers tell an absent key from zero.
type menuBarFile struct {
	MenuBar *struct {
		Enabled  *bool `toml:"enabled"`
		MinWidth *int  `toml:"min_width"`
		ShowTime *bool `toml:"show_time"`
		WarnFace *bool `toml:"warn_face"`
	} `toml:"menubar"`
}

// MenuBarPath returns the config file path: $POMI_CONFIG, else
// $XDG_CONFIG_HOME/pomi/config.toml, else ~/.config/pomi/config.toml.
func MenuBarPath(home string, getenv func(string) string) string {
	if p := getenv(EnvConfig); p != "" {
		return p
	}
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "pomi", "config.toml")
	}
	return filepath.Join(home, ".config", "pomi", "config.toml")
}

// LoadMenuBar reads the [menubar] table from path, then applies
// $POMI_MENUBAR. A missing file or empty path gives the defaults; a file that
// does not parse, has an unknown key or holds an invalid value is an error
// that names the file and key.
func LoadMenuBar(path string, getenv func(string) string) (MenuBar, error) {
	mb, err := readMenuBarFile(path)
	if err != nil {
		return MenuBar{}, err
	}
	if raw := getenv(EnvMenuBar); raw != "" {
		on, err := parseEnvBool(raw)
		if err != nil {
			return MenuBar{}, fmt.Errorf("%s=%q: %w", EnvMenuBar, raw, err)
		}
		mb.Enabled = on
	}
	return mb, nil
}

// readMenuBarFile applies the file over the defaults.
func readMenuBarFile(path string) (MenuBar, error) {
	mb := DefaultMenuBar()
	if path == "" {
		return mb, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return mb, nil
	}
	if err != nil {
		return MenuBar{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var f menuBarFile
	dec := toml.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return MenuBar{}, fmt.Errorf("config %s: %w", path, err)
	}
	if f.MenuBar == nil {
		return mb, nil
	}
	t := f.MenuBar
	setBool(&mb.Enabled, t.Enabled)
	setBool(&mb.ShowTime, t.ShowTime)
	setBool(&mb.WarnFace, t.WarnFace)
	if t.MinWidth != nil {
		mb.MinWidth = *t.MinWidth
	}
	if mb.MinWidth < minMenuBarWidth || mb.MinWidth > maxMenuBarWidth {
		return MenuBar{}, fmt.Errorf("config %s: menubar.min_width must be %d to %d, got %d",
			path, minMenuBarWidth, maxMenuBarWidth, mb.MinWidth)
	}
	return mb, nil
}

// setBool copies *src into dst when the key was present.
func setBool(dst *bool, src *bool) {
	if src != nil {
		*dst = *src
	}
}

// parseEnvBool reads the on/off spellings the env accepts.
func parseEnvBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "1", "true":
		return true, nil
	case "0", "false":
		return false, nil
	}
	return false, errors.New("want 1, true, 0 or false")
}
