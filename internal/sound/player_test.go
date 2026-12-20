package sound

import (
	"bytes"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

type startedCmd struct {
	name string
	args []string
}

type fakeRunner struct {
	started []startedCmd
	err     error
}

func (r *fakeRunner) Start(name string, args ...string) error {
	r.started = append(r.started, startedCmd{name, args})
	return r.err
}

func TestBeepPlayerWritesBell(t *testing.T) {
	var out bytes.Buffer

	err := beepPlayer{w: &out}.Play(Ping)

	if err != nil || out.String() != "\a" {
		t.Errorf("Play() wrote %q, err %v; want %q", out.String(), err, "\a")
	}
}

func TestNewPlayerFallsBackToBeepWhenNoSystemPlayer(t *testing.T) {
	restore := lookPath
	t.Cleanup(func() { lookPath = restore })
	lookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	var out bytes.Buffer

	p := newPlayer(NewLibrary(t.TempDir(), t.TempDir()), &fakeRunner{}, &out)
	if err := p.Play(Ping); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "\a") {
		t.Errorf("expected terminal bell fallback, got %q", out.String())
	}
}

func TestCommandPlayerStartsCommandWithSoundPath(t *testing.T) {
	lib := NewLibrary(t.TempDir(), t.TempDir())
	run := &fakeRunner{}
	p := commandPlayer{lib: lib, run: run, name: "play", args: []string{"-q"}}

	if err := p.Play(Ping); err != nil {
		t.Fatal(err)
	}

	path, _ := lib.Path(Ping)
	want := []startedCmd{{"play", []string{"-q", path}}}
	if len(run.started) != 1 || run.started[0].name != want[0].name || !slices.Equal(run.started[0].args, want[0].args) {
		t.Errorf("started %v, want %v", run.started, want)
	}
}

func TestCommandPlayerReportsRunnerError(t *testing.T) {
	boom := errors.New("exec failed")
	p := commandPlayer{lib: NewLibrary(t.TempDir(), t.TempDir()), run: &fakeRunner{err: boom}, name: "play"}

	if err := p.Play(Ping); !errors.Is(err, boom) {
		t.Errorf("Play() = %v, want %v", err, boom)
	}
}

func TestCommandPlayerRejectsInvalidSound(t *testing.T) {
	run := &fakeRunner{}
	p := commandPlayer{lib: NewLibrary(t.TempDir(), t.TempDir()), run: run, name: "play"}

	if err := p.Play("bogus"); err == nil || len(run.started) != 0 {
		t.Errorf("Play(bogus) err=%v started=%v, want error and no process", err, run.started)
	}
}

func TestExecRunnerReportsMissingExecutable(t *testing.T) {
	err := (execRunner{}).Start("pomi-no-such-executable")

	if err == nil {
		t.Error("Start() = nil, want error for missing executable")
	}
}
