package sound

import (
	"os/exec"
	"slices"
	"testing"
)

func fakeLookPath(available ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		if slices.Contains(available, name) {
			return "/usr/bin/" + name, nil
		}
		return "", exec.ErrNotFound
	}
}

func TestLinuxPlayerPrefersPaplay(t *testing.T) {
	restore := lookPath
	t.Cleanup(func() { lookPath = restore })
	lookPath = fakeLookPath("paplay", "aplay")
	lib := NewLibrary(t.TempDir(), t.TempDir())
	run := &fakeRunner{}

	p, ok := newSystemPlayer(lib, run)
	if !ok {
		t.Fatal("expected a system player")
	}
	_ = p.Play(Ping)

	path, _ := lib.Path(Ping)
	if run.started[0].name != "paplay" || !slices.Equal(run.started[0].args, []string{path}) {
		t.Errorf("started %v, want paplay %s", run.started, path)
	}
}

func TestLinuxPlayerFallsBackToAplay(t *testing.T) {
	restore := lookPath
	t.Cleanup(func() { lookPath = restore })
	lookPath = fakeLookPath("aplay")
	lib := NewLibrary(t.TempDir(), t.TempDir())
	run := &fakeRunner{}

	p, ok := newSystemPlayer(lib, run)
	if !ok {
		t.Fatal("expected a system player")
	}
	_ = p.Play(Ping)

	path, _ := lib.Path(Ping)
	if run.started[0].name != "aplay" || !slices.Equal(run.started[0].args, []string{"-q", path}) {
		t.Errorf("started %v, want aplay -q %s", run.started, path)
	}
}

func TestLinuxPlayerReportsNoneWhenMissing(t *testing.T) {
	restore := lookPath
	t.Cleanup(func() { lookPath = restore })
	lookPath = fakeLookPath()

	if _, ok := newSystemPlayer(NewLibrary("", ""), &fakeRunner{}); ok {
		t.Error("ok = true, want false")
	}
}
