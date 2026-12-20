package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func noEnv(string) string { return "" }

func TestDefaultMenuBar(t *testing.T) {
	want := MenuBar{Enabled: true, MinWidth: 10, ShowTime: true, WarnFace: true}
	if got := DefaultMenuBar(); got != want {
		t.Errorf("DefaultMenuBar = %+v, want %+v", got, want)
	}
}

func TestLoadMenuBarMissingFileGivesDefaults(t *testing.T) {
	got, err := LoadMenuBar(filepath.Join(t.TempDir(), "nope.toml"), noEnv)
	if err != nil || got != DefaultMenuBar() {
		t.Errorf("got %+v, %v; want defaults", got, err)
	}
}

func TestLoadMenuBarEmptyPathGivesDefaults(t *testing.T) {
	got, err := LoadMenuBar("", noEnv)
	if err != nil || got != DefaultMenuBar() {
		t.Errorf("got %+v, %v; want defaults", got, err)
	}
}

func TestLoadMenuBarReadsEveryKey(t *testing.T) {
	path := writeConfig(t, "[menubar]\nenabled = false\nmin_width = 14\nshow_time = false\nwarn_face = false\n")
	got, err := LoadMenuBar(path, noEnv)
	want := MenuBar{Enabled: false, MinWidth: 14, ShowTime: false, WarnFace: false}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestLoadMenuBarKeepsDefaultForAbsentKeys(t *testing.T) {
	got, err := LoadMenuBar(writeConfig(t, "[menubar]\nmin_width = 8\n"), noEnv)
	want := DefaultMenuBar()
	want.MinWidth = 8
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestLoadMenuBarMinWidthRange(t *testing.T) {
	for _, tt := range []struct {
		width int
		ok    bool
	}{{5, false}, {6, true}, {20, true}, {21, false}, {0, false}, {-3, false}} {
		body := "[menubar]\nmin_width = " + itoa(tt.width) + "\n"
		_, err := LoadMenuBar(writeConfig(t, body), noEnv)
		if (err == nil) != tt.ok {
			t.Errorf("min_width %d: err = %v, want ok=%v", tt.width, err, tt.ok)
		}
		if err != nil && !strings.Contains(err.Error(), "min_width") {
			t.Errorf("min_width %d: error %q should name the key", tt.width, err)
		}
	}
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func TestLoadMenuBarRejectsBadFiles(t *testing.T) {
	for name, body := range map[string]string{
		"wrong type for enabled":   "[menubar]\nenabled = \"yes\"\n",
		"wrong type for min_width": "[menubar]\nmin_width = \"wide\"\n",
		"wrong type for show_time": "[menubar]\nshow_time = 1\n",
		"wrong type for warn_face": "[menubar]\nwarn_face = \"no\"\n",
		"unknown key":              "[menubar]\nshow_clock = true\n",
		"not toml":                 "[menubar\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeConfig(t, body)
			_, err := LoadMenuBar(path, noEnv)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error %q should name the file", err)
			}
		})
	}
}

func TestLoadMenuBarEnvOverridesFile(t *testing.T) {
	path := writeConfig(t, "[menubar]\nenabled = true\n")
	for env, want := range map[string]bool{"0": false, "false": false, "1": true, "true": true} {
		got, err := LoadMenuBar(path, func(string) string { return env })
		if err != nil || got.Enabled != want {
			t.Errorf("POMI_MENUBAR=%s: got %+v, %v; want enabled=%v", env, got, err, want)
		}
	}
}

func TestLoadMenuBarEnvCanEnableOverFile(t *testing.T) {
	path := writeConfig(t, "[menubar]\nenabled = false\n")
	got, err := LoadMenuBar(path, func(string) string { return "1" })
	if err != nil || !got.Enabled {
		t.Errorf("got %+v, %v; want enabled", got, err)
	}
}

func TestLoadMenuBarRejectsBadEnv(t *testing.T) {
	_, err := LoadMenuBar("", func(string) string { return "maybe" })
	if err == nil || !strings.Contains(err.Error(), EnvMenuBar) {
		t.Errorf("err = %v, want one naming %s", err, EnvMenuBar)
	}
}

func TestMenuBarPath(t *testing.T) {
	env := map[string]string{}
	get := func(k string) string { return env[k] }
	if got := MenuBarPath("/home/u", get); got != filepath.Join("/home/u", ".config", "pomi", "config.toml") {
		t.Errorf("default path = %q", got)
	}
	env["XDG_CONFIG_HOME"] = "/xdg"
	if got := MenuBarPath("/home/u", get); got != filepath.Join("/xdg", "pomi", "config.toml") {
		t.Errorf("xdg path = %q", got)
	}
	env[EnvConfig] = "/custom.toml"
	if got := MenuBarPath("/home/u", get); got != "/custom.toml" {
		t.Errorf("override path = %q", got)
	}
}
