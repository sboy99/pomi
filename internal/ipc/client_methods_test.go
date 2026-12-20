package ipc_test

import (
	"errors"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

var _ view.Controller = (*ipc.Client)(nil)

func TestClientMethodsSendActionAndReturnState(t *testing.T) {
	want := machine.State{Life: 2, Remaining: 90 * time.Second}
	calls := map[ipc.Action]func(*ipc.Client) (machine.State, error){
		ipc.ActionStatus: (*ipc.Client).Status,
		ipc.ActionStop:   (*ipc.Client).Stop,
		ipc.ActionStart: func(c *ipc.Client) (machine.State, error) {
			return c.Start(machine.DefaultSettings(), true, true)
		},
	}
	for a, call := range calls {
		t.Run(string(a), func(t *testing.T) {
			h := newFake(ipc.OKResponse(&want))
			c := ipc.NewClient(startServer(t, h))

			got, err := call(c)

			if err != nil || got != want {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if req := <-h.got; req.Action != a {
				t.Fatalf("action %q, want %q", req.Action, a)
			}
		})
	}
}

func TestClientStateUsesStatusAction(t *testing.T) {
	h := newFake(ipc.OKResponse(&machine.State{Life: 1}))
	c := ipc.NewClient(startServer(t, h))

	got, err := c.State()

	if err != nil || got.Life != 1 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if req := <-h.got; req.Action != ipc.ActionStatus {
		t.Fatalf("action %q", req.Action)
	}
}

func TestClientStartSendsSettingsAndFlags(t *testing.T) {
	h := newFake(ipc.OKResponse(&machine.State{}))
	c := ipc.NewClient(startServer(t, h))
	s := machine.DefaultSettings()

	if _, err := c.Start(s, true, true); err != nil {
		t.Fatal(err)
	}

	req := <-h.got
	if req.Settings == nil || *req.Settings != s || !req.Hush || !req.NoNotify {
		t.Fatalf("req=%+v", req)
	}
}

func TestClientErrorOnlyMethods(t *testing.T) {
	calls := map[ipc.Action]func(*ipc.Client) error{
		ipc.ActionPause:    (*ipc.Client).Pause,
		ipc.ActionResume:   (*ipc.Client).Resume,
		ipc.ActionSkip:     (*ipc.Client).Skip,
		ipc.ActionShutdown: (*ipc.Client).Shutdown,
	}
	for a, call := range calls {
		t.Run(string(a), func(t *testing.T) {
			h := newFake(ipc.OKResponse(nil))
			c := ipc.NewClient(startServer(t, h))

			if err := call(c); err != nil {
				t.Fatal(err)
			}
			if req := <-h.got; req.Action != a {
				t.Fatalf("action %q, want %q", req.Action, a)
			}
		})
	}
}

func TestClientMapsMachineErrors(t *testing.T) {
	cases := map[string]struct {
		call func(*ipc.Client) error
		want error
	}{
		"pause":    {(*ipc.Client).Pause, machine.ErrAlreadyPaused},
		"resume":   {(*ipc.Client).Resume, machine.ErrNotPaused},
		"skip":     {(*ipc.Client).Skip, machine.ErrNotRunning},
		"state":    {func(c *ipc.Client) error { _, err := c.State(); return err }, machine.ErrNotRunning},
		"stop":     {func(c *ipc.Client) error { _, err := c.Stop(); return err }, machine.ErrNotRunning},
		"status":   {func(c *ipc.Client) error { _, err := c.Status(); return err }, machine.ErrNotRunning},
		"start":    {func(c *ipc.Client) error { _, err := c.Start(machine.DefaultSettings(), false, false); return err }, machine.ErrAlreadyRunning},
		"shutdown": {(*ipc.Client).Shutdown, machine.ErrNotRunning},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := ipc.NewClient(startServer(t, newFake(ipc.ErrorResponse(tc.want))))

			if err := tc.call(c); !errors.Is(err, tc.want) {
				t.Fatalf("err=%v, want %v", err, tc.want)
			}
		})
	}
}

func TestClientMethodsReportDaemonNotRunning(t *testing.T) {
	c := ipc.NewClient("/tmp/pomi-none.sock")

	if _, err := c.State(); !errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("err=%v", err)
	}
}

func TestClientStateRejectsOKReplyWithoutState(t *testing.T) {
	c := ipc.NewClient(startServer(t, newFake(ipc.OKResponse(nil))))

	if _, err := c.State(); err == nil {
		t.Fatal("want error for missing state")
	}
}
