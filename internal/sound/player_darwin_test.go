package sound

import (
	"slices"
	"testing"
)

func TestDarwinPlayerUsesAfplay(t *testing.T) {
	lib := NewLibrary(t.TempDir(), t.TempDir())
	run := &fakeRunner{}
	restore := lookPath
	t.Cleanup(func() { lookPath = restore })
	lookPath = func(name string) (string, error) { return "/usr/bin/" + name, nil }

	p, ok := newSystemPlayer(lib, run)
	if !ok {
		t.Fatal("no system player on darwin")
	}
	if err := p.Play(Chime); err != nil {
		t.Fatal(err)
	}

	path, _ := lib.Path(Chime)
	if len(run.started) != 1 || run.started[0].name != "afplay" || !slices.Equal(run.started[0].args, []string{path}) {
		t.Errorf("started %v, want afplay %s", run.started, path)
	}
}
