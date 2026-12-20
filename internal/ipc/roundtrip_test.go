package ipc_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

// fakeHandler records requests and answers with a canned response.
type fakeHandler struct {
	resp ipc.Response
	got  chan ipc.Request
}

func (f *fakeHandler) Handle(_ context.Context, req ipc.Request) ipc.Response {
	f.got <- req
	return f.resp
}

// startServer serves h on a socket in a short temp dir (macOS limits socket
// paths to 104 bytes) and returns the socket path.
func startServer(t *testing.T, h ipc.Handler) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "pomi")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")
	ln, err := ipc.Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- ipc.Serve(ctx, ln, h) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	return path
}

func newFake(resp ipc.Response) *fakeHandler {
	return &fakeHandler{resp: resp, got: make(chan ipc.Request, 4)}
}

func TestRoundTripEveryAction(t *testing.T) {
	state := &machine.State{}
	actions := []ipc.Action{
		ipc.ActionPing, ipc.ActionStart, ipc.ActionPause, ipc.ActionResume,
		ipc.ActionSkip, ipc.ActionStop, ipc.ActionStatus, ipc.ActionShutdown,
	}
	for _, a := range actions {
		t.Run(string(a), func(t *testing.T) {
			h := newFake(ipc.OKResponse(state))
			c := ipc.NewClient(startServer(t, h))

			resp, err := c.Do(ipc.NewRequest(a))

			if err != nil || !resp.OK || resp.State == nil {
				t.Fatalf("resp=%+v err=%v", resp, err)
			}
			if got := <-h.got; got.Action != a {
				t.Fatalf("handler saw %q, want %q", got.Action, a)
			}
		})
	}
}

func TestStartOverTheWireCarriesSettingsAndFlags(t *testing.T) {
	h := newFake(ipc.OKResponse(nil))
	c := ipc.NewClient(startServer(t, h))
	settings := machine.Settings{}

	if _, err := c.Do(ipc.NewStartRequest(settings, true, true)); err != nil {
		t.Fatal(err)
	}

	got := <-h.got
	if got.Settings == nil || !got.Hush || !got.NoNotify {
		t.Fatalf("handler saw %+v", got)
	}
}

func TestPing(t *testing.T) {
	c := ipc.NewClient(startServer(t, newFake(ipc.OKResponse(nil))))
	if err := c.Ping(); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestHandlerErrorBecomesMachineError(t *testing.T) {
	h := newFake(ipc.ErrorResponse(machine.ErrAlreadyPaused))
	c := ipc.NewClient(startServer(t, h))

	_, err := c.Do(ipc.NewRequest(ipc.ActionPause))

	if !errors.Is(err, machine.ErrAlreadyPaused) {
		t.Fatalf("err = %v, want ErrAlreadyPaused", err)
	}
}

func TestSocketMode(t *testing.T) {
	path := startServer(t, newFake(ipc.OKResponse(nil)))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("mode = %o, want 600", perm)
	}
}

// rawExchange writes line to the socket and decodes the single reply.
func rawExchange(t *testing.T, path, line string) ipc.Response {
	t.Helper()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Write([]byte(line + "\n")); err != nil {
		t.Fatal(err)
	}
	var resp ipc.Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestUnknownActionIsInvalid(t *testing.T) {
	h := newFake(ipc.OKResponse(nil))
	path := startServer(t, h)

	resp := rawExchange(t, path, `{"v":1,"action":"explode"}`)

	if resp.OK || resp.Code != ipc.CodeInvalid {
		t.Fatalf("resp = %+v", resp)
	}
	if len(h.got) != 0 {
		t.Fatal("handler must not see an unknown action")
	}
}

func TestUnknownActionErrorKeepsMessage(t *testing.T) {
	c := ipc.NewClient(startServer(t, newFake(ipc.OKResponse(nil))))

	_, err := c.Do(ipc.Request{Version: ipc.Version, Action: "explode"})

	if !errors.Is(err, machine.ErrInvalidSettings) {
		t.Fatalf("err = %v, want ErrInvalidSettings", err)
	}
	if got := err.Error(); !strings.Contains(got, "explode") {
		t.Fatalf("message lost: %q", got)
	}
}

func TestWrongVersionIsMismatch(t *testing.T) {
	h := newFake(ipc.OKResponse(nil))
	path := startServer(t, h)

	resp := rawExchange(t, path, `{"v":99,"action":"ping"}`)

	if resp.OK || resp.Code != ipc.CodeVersionMismatch {
		t.Fatalf("resp = %+v", resp)
	}
	if len(h.got) != 0 {
		t.Fatal("handler must not see a mismatched version")
	}
}

func TestMalformedJSONIsInvalid(t *testing.T) {
	path := startServer(t, newFake(ipc.OKResponse(nil)))
	resp := rawExchange(t, path, `not json`)
	if resp.OK || resp.Code != ipc.CodeInvalid {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestClientWithoutServerReportsDaemonNotRunning(t *testing.T) {
	c := ipc.NewClient("/tmp/pomi-no-such.sock")
	if _, err := c.Do(ipc.NewRequest(ipc.ActionPing)); !errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("err = %v, want ErrDaemonNotRunning", err)
	}
	if err := c.Ping(); !errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("Ping err = %v", err)
	}
}

func TestClientDefaultTimeout(t *testing.T) {
	if got := ipc.NewClient("x").Timeout; got != 3*time.Second {
		t.Fatalf("Timeout = %v, want 3s", got)
	}
}

func TestOtherDialErrorsAreNotReportedAsDaemonNotRunning(t *testing.T) {
	tooLong := "/tmp/" + strings.Repeat("x", 300)
	c := ipc.NewClient(tooLong)

	_, err := c.Do(ipc.NewRequest(ipc.ActionPing))

	if err == nil || errors.Is(err, ipc.ErrDaemonNotRunning) {
		t.Fatalf("err = %v, want a non-ErrDaemonNotRunning dial error", err)
	}
}
