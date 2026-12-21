package cli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

// fakeRemote records calls and returns scripted results.
type fakeRemote struct {
	calls    []string
	actErr   error
	state    machine.State
	stateErr error
	shutdown error
}

func (f *fakeRemote) Shutdown() error { f.calls = append(f.calls, "shutdown"); return f.shutdown }

func (f *fakeRemote) Pause() error  { f.calls = append(f.calls, "pause"); return f.actErr }
func (f *fakeRemote) Resume() error { f.calls = append(f.calls, "resume"); return f.actErr }
func (f *fakeRemote) Skip() error   { f.calls = append(f.calls, "skip"); return f.actErr }
func (f *fakeRemote) Stop() (machine.State, error) {
	f.calls = append(f.calls, "stop")
	return f.state, f.actErr
}
func (f *fakeRemote) State() (machine.State, error) {
	f.calls = append(f.calls, "state")
	return f.state, f.stateErr
}

// The ipc client must satisfy the Remote interface.
var _ cli.Remote = (*ipc.Client)(nil)

func runRemote(t *testing.T, remote cli.Remote, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	root := cli.NewRoot("pomi dev", &fakeStarter{}, remote, &fakeWatcher{}, noDaemon)
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	code = cli.Run(root, args)
	return out.String(), errOut.String(), code
}

func focusState(remaining time.Duration) machine.State {
	return machine.State{
		Status:    machine.StatusPaused,
		Phase:     machine.Phase{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 2},
		Remaining: remaining,
		Life:      2,
		Lives:     4,
	}
}

func breakState(remaining time.Duration) machine.State {
	s := focusState(remaining)
	s.Phase = machine.Phase{Kind: machine.PhaseBreak, Length: 5 * time.Minute, Life: 2}
	return s
}

func TestControlCommandsAndAliasesReachRemote(t *testing.T) {
	cases := map[string][]string{
		"pause":  {"pause", "loaf", "hold"},
		"resume": {"resume", "wake", "continue", "unpause"},
		"skip":   {"skip", "hop", "next"},
	}
	for action, names := range cases {
		for _, name := range names {
			t.Run(name, func(t *testing.T) {
				remote := &fakeRemote{state: focusState(12 * time.Minute)}

				_, stderr, code := runRemote(t, remote, name)

				if code != 0 || stderr != "" {
					t.Fatalf("code=%d stderr=%q", code, stderr)
				}
				want := []string{action, "state"}
				if fmt.Sprint(remote.calls) != fmt.Sprint(want) {
					t.Errorf("calls = %v, want %v", remote.calls, want)
				}
			})
		}
	}
}

func TestControlSuccessMessages(t *testing.T) {
	cases := []struct {
		name  string
		args  string
		state machine.State
		want  string
	}{
		{"pause", "loaf", focusState(12 * time.Minute), "Pomi is loafing. 12 minutes left.\n"},
		{"pause one minute", "loaf", focusState(time.Minute), "Pomi is loafing. 1 minute left.\n"},
		{"pause seconds", "loaf", focusState(40 * time.Second), "Pomi is loafing. 40 seconds left.\n"},
		{"resume focus", "wake", focusState(12 * time.Minute), "Pomi is hunting again. 12 minutes left.\n"},
		{"resume break", "wake", breakState(3 * time.Minute), "Pomi is napping again. 3 minutes left.\n"},
		{"skip to focus", "hop", focusState(25 * time.Minute), "Pomi hopped to pomo 2 of 4. 25 minutes of focus.\n"},
		{"skip to open-ended focus", "hop", func() machine.State { s := focusState(25 * time.Minute); s.Lives = 0; return s }(), "Pomi hopped to pomo 2. 25 minutes of focus.\n"},
		{"skip to break", "hop", breakState(5 * time.Minute), "Pomi hopped to doro. 5 minutes of napping.\n"},
		{"skip to end", "hop", machine.State{Status: machine.StatusDone}, "Pomi hopped to the end. All done.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stdout, _, code := runRemote(t, &fakeRemote{state: c.state}, c.args)

			if code != 0 || stdout != c.want {
				t.Errorf("code=%d stdout=%q, want %q", code, stdout, c.want)
			}
		})
	}
}

func TestControlErrorMessages(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"machine not running", machine.ErrNotRunning, "Pomi isn't running. Start with pomi purr.\n"},
		{"daemon not running", fmt.Errorf("%w: dial", ipc.ErrDaemonNotRunning), "Pomi isn't running. Start with pomi purr.\n"},
		{"already paused", machine.ErrAlreadyPaused, "Pomi is already loafing.\n"},
		{"not paused", machine.ErrNotPaused, "Pomi isn't loafing.\n"},
		{"other", errors.New("boom"), "Pomi: boom\n"},
	}
	for _, c := range cases {
		for _, cmd := range []string{"loaf", "wake", "hop"} {
			t.Run(c.name+"/"+cmd, func(t *testing.T) {
				remote := &fakeRemote{actErr: c.err}

				stdout, stderr, code := runRemote(t, remote, cmd)

				if code != 1 || stdout != "" || stderr != c.want {
					t.Errorf("code=%d stdout=%q stderr=%q, want stderr %q", code, stdout, stderr, c.want)
				}
			})
		}
	}
}

func TestControlStateErrorIsReported(t *testing.T) {
	remote := &fakeRemote{stateErr: machine.ErrNotRunning}

	_, stderr, code := runRemote(t, remote, "loaf")

	if code != 1 || stderr != "Pomi isn't running. Start with pomi purr.\n" {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestStatusAndStopAliasesReachRemote(t *testing.T) {
	cases := map[string][]string{
		"state": {"peek", "status", "time", "left"},
		"stop":  {"stop", "quit", "end", "cancel"},
	}
	for call, names := range cases {
		for _, name := range names {
			t.Run(name, func(t *testing.T) {
				remote := &fakeRemote{state: focusState(12 * time.Minute)}

				_, stderr, code := runRemote(t, remote, name)

				if code != 0 || stderr != "" {
					t.Fatalf("code=%d stderr=%q", code, stderr)
				}
				if fmt.Sprint(remote.calls) != fmt.Sprint([]string{call}) {
					t.Errorf("calls = %v, want [%s]", remote.calls, call)
				}
			})
		}
	}
}

func TestStatusLines(t *testing.T) {
	running := func(s machine.State) machine.State { s.Status = machine.StatusRunning; return s }
	openEnded := running(focusState(12 * time.Minute))
	openEnded.Lives = 0
	cases := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"running focus", running(focusState(12 * time.Minute)), "Pomi is hunting. 12 minutes left, pomo 2 of 4.\n"},
		{"running open-ended focus", openEnded, "Pomi is hunting. 12 minutes left, pomo 2.\n"},
		{"running break", running(breakState(3 * time.Minute)), "Pomi is napping. 3 minutes left, doro after pomo 2.\n"},
		{"paused", focusState(40 * time.Second), "Pomi is loafing. 40 seconds left.\n"},
		{"idle", machine.State{Status: machine.StatusIdle}, "Pomi is napping. Nothing is running. Start with pomi purr.\n"},
		{"done", machine.State{Status: machine.StatusDone}, "Pomi is napping. Nothing is running. Start with pomi purr.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stdout, _, code := runRemote(t, &fakeRemote{state: c.state}, "peek")

			if code != 0 || stdout != c.want {
				t.Errorf("code=%d stdout=%q, want %q", code, stdout, c.want)
			}
		})
	}
}

func TestStopPrintsGoodbyeWithPomoCount(t *testing.T) {
	cases := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"stopped in break", breakState(3 * time.Minute), "Pomi going home. 2 pomos done.\n"},
		{"stopped mid focus", focusState(3 * time.Minute), "Pomi going home. 1 pomo done.\n"},
		{"stopped in first focus", func() machine.State { s := focusState(time.Minute); s.Life = 1; return s }(), "Pomi going home. 0 pomos done.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stdout, _, code := runRemote(t, &fakeRemote{state: c.state}, "stop")

			if code != 0 || stdout != c.want {
				t.Errorf("code=%d stdout=%q, want %q", code, stdout, c.want)
			}
		})
	}
}

func TestStopWithNothingRunningSaysNotRunningInsteadOfZeroPomos(t *testing.T) {
	for _, status := range []machine.Status{machine.StatusIdle, machine.StatusDone} {
		t.Run(string(status), func(t *testing.T) {
			stdout, _, code := runRemote(t, &fakeRemote{state: machine.State{Status: status}}, "stop")

			if code != 0 || stdout != "Pomi isn't running. Start with pomi purr.\n" {
				t.Errorf("code=%d stdout=%q", code, stdout)
			}
		})
	}
}

type userFacingErr struct{}

func (userFacingErr) Error() string { return "Pomi went home unexpectedly" }
func (userFacingErr) UserFacing()   {}

type failingStarter struct{ err error }

func (f failingStarter) Start(context.Context, machine.Settings, config.Options) error { return f.err }

func TestUserFacingErrorsArePrintedOnceWithoutPrefix(t *testing.T) {
	_, stderr, code := run(t, failingStarter{userFacingErr{}}, "start")

	if code != 1 || stderr != "Pomi went home unexpectedly\n" {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}

func TestStatusAndStopWithoutDaemon(t *testing.T) {
	for _, cmd := range []string{"peek", "stop"} {
		t.Run(cmd, func(t *testing.T) {
			remote := &fakeRemote{actErr: ipc.ErrDaemonNotRunning, stateErr: ipc.ErrDaemonNotRunning}

			stdout, stderr, code := runRemote(t, remote, cmd)

			if code != 1 || stdout != "" || stderr != "Pomi isn't running. Start with pomi purr.\n" {
				t.Errorf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
			}
		})
	}
}
