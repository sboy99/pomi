package ipc_test

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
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

	// The server drops the connection once its deadline passes: we see EOF,
	// not our own (much later) read timeout.
	_ = silent.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = silent.Read(make([]byte, 16))
	var ne net.Error
	if err == nil || (errors.As(err, &ne) && ne.Timeout()) {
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
