package ipc_test

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/ipc"
)

func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "pomi")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestListenRemovesStaleSocket(t *testing.T) {
	path := filepath.Join(shortDir(t), "s.sock")
	stale, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	stale.(*net.UnixListener).SetUnlinkOnClose(false)
	_ = stale.Close() // file stays, nobody answers

	ln, err := ipc.Listen(path)

	if err != nil {
		t.Fatalf("Listen over stale socket: %v", err)
	}
	_ = ln.Close()
}

func TestListenReportsAddressInUseWhenServerIsLive(t *testing.T) {
	path := startServer(t, newFake(ipc.OKResponse(nil)))

	ln, err := ipc.Listen(path)

	if !errors.Is(err, ipc.ErrAddressInUse) {
		t.Fatalf("err = %v, want ErrAddressInUse", err)
	}
	if ln != nil {
		_ = ln.Close()
	}
	if err := ipc.NewClient(path).Ping(); err != nil {
		t.Fatalf("live server was disturbed: %v", err)
	}
}

func TestSilentClientHitsDeadlineAndOthersAreServed(t *testing.T) {
	t.Cleanup(ipc.SetConnDeadline(200 * time.Millisecond))
	path := startServer(t, newFake(ipc.OKResponse(nil)))
	silent, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = silent.Close() }()

	if err := ipc.NewClient(path).Ping(); err != nil {
		t.Fatalf("other client blocked by silent one: %v", err)
	}

	// The server answers with a read error and closes once its deadline
	// passes: we reach EOF, not our own (much later) read timeout.
	_ = silent.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.ReadAll(silent); err != nil {
		t.Fatalf("silent connection not closed by server deadline: %v", err)
	}
}

// blockingHandler holds requests until release is closed.
type blockingHandler struct {
	entered chan struct{}
	release chan struct{}
}

func (b *blockingHandler) Handle(context.Context, ipc.Request) ipc.Response {
	b.entered <- struct{}{}
	<-b.release
	return ipc.OKResponse(nil)
}

func TestServeWaitsForOpenConnectionsOnCancel(t *testing.T) {
	path := filepath.Join(shortDir(t), "s.sock")
	ln, err := ipc.Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	h := &blockingHandler{entered: make(chan struct{}, 1), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- ipc.Serve(ctx, ln, h) }()
	pinged := make(chan error, 1)
	go func() { pinged <- ipc.NewClient(path).Ping() }()
	<-h.entered

	cancel()

	select {
	case err := <-served:
		t.Fatalf("Serve returned (%v) while a connection was still open", err)
	case <-time.After(150 * time.Millisecond):
	}
	close(h.release)
	if err := <-served; err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if err := <-pinged; err != nil {
		t.Fatalf("in-flight request lost: %v", err)
	}
}

func TestListenNeverExposesSocketWithLooseMode(t *testing.T) {
	path := filepath.Join(shortDir(t), "s.sock")
	old := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(old) })
	var modeAtBind os.FileMode
	t.Cleanup(ipc.SetAfterBind(func(p string) {
		if info, err := os.Lstat(p); err == nil {
			modeAtBind = info.Mode().Perm()
		}
	}))

	ln, err := ipc.Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	if modeAtBind != 0o600 {
		t.Fatalf("mode at bind = %o, want 600", modeAtBind)
	}
}

func TestListenLeavesNonSocketFileAlone(t *testing.T) {
	path := filepath.Join(shortDir(t), "s.sock")
	if err := os.WriteFile(path, []byte("precious"), 0o600); err != nil {
		t.Fatal(err)
	}

	ln, err := ipc.Listen(path)

	if err == nil {
		_ = ln.Close()
		t.Fatal("Listen succeeded over a regular file")
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil || string(data) != "precious" {
		t.Fatalf("file was touched: %q, %v", data, readErr)
	}
}

func TestListenLeavesDirectoryAlone(t *testing.T) {
	path := filepath.Join(shortDir(t), "s.sock")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	if ln, err := ipc.Listen(path); err == nil {
		_ = ln.Close()
		t.Fatal("Listen succeeded over a directory")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("directory removed: %v", err)
	}
}

// slowHandler takes longer than the connection deadline to answer.
type slowHandler struct{ delay time.Duration }

func (s slowHandler) Handle(context.Context, ipc.Request) ipc.Response {
	time.Sleep(s.delay)
	return ipc.OKResponse(nil)
}

func TestSlowHandlerStillDeliversReply(t *testing.T) {
	t.Cleanup(ipc.SetConnDeadline(200 * time.Millisecond))
	path := startServer(t, slowHandler{delay: 350 * time.Millisecond})
	c := ipc.NewClient(path)
	c.Timeout = 3 * time.Second

	if err := c.Ping(); err != nil {
		t.Fatalf("reply lost after slow handler: %v", err)
	}
}
