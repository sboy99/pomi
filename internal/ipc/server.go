package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"syscall"
	"time"
)

const (
	socketMode   = 0o600
	privateUmask = 0o177
)

// connDeadline bounds one request/response exchange on a server connection.
// It is a variable only so tests can shorten it.
var connDeadline = 5 * time.Second

// afterBind runs between bind and chmod in Listen. It is a variable only so
// tests can observe the socket's mode at that moment.
var afterBind = func(string) {}

// umaskMu serializes the process-wide umask change made while binding.
var umaskMu sync.Mutex

// ErrAddressInUse means a live server already answers on the socket.
var ErrAddressInUse = errors.New("address already in use")

// Handler handles one request and returns its response.
type Handler interface {
	Handle(ctx context.Context, req Request) Response
}

// Listen binds a Unix socket at path with mode 0600. A leftover socket file
// that nobody answers on is removed; a live server yields ErrAddressInUse and
// any other kind of file is left alone and reported as an error.
func Listen(path string) (net.Listener, error) {
	if err := clearStaleSocket(path); err != nil {
		return nil, err
	}
	ln, err := bindPrivate(path)
	if err != nil {
		return nil, err
	}
	afterBind(path)
	if err := os.Chmod(path, socketMode); err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("chmod socket: %w", err)
	}
	return ln, nil
}

// bindPrivate binds with a restrictive umask so the socket is never visible
// with looser permissions, even briefly.
func bindPrivate(path string) (net.Listener, error) {
	umaskMu.Lock()
	defer umaskMu.Unlock()
	prev := syscall.Umask(privateUmask)
	defer syscall.Umask(prev)
	return net.Listen("unix", path)
}

func clearStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat socket path: %w", err)
	}
	if info.Mode().Type() != os.ModeSocket {
		return fmt.Errorf("%s exists and is not a socket", path)
	}
	if err := NewClient(path).Ping(); !errors.Is(err, ErrDaemonNotRunning) {
		return fmt.Errorf("%w: %s", ErrAddressInUse, path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale socket: %w", err)
	}
	return nil
}

// Serve answers one request per connection through h until ctx is cancelled,
// then closes ln and waits for open connections to finish.
func Serve(ctx context.Context, ln net.Listener, h Handler) error {
	var wg sync.WaitGroup
	stop := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stop()
	defer wg.Wait()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("accept: %w", err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			serveConn(ctx, conn, h)
		}()
	}
}

func serveConn(ctx context.Context, conn net.Conn, h Handler) {
	defer func() { _ = conn.Close() }()
	if err := conn.SetReadDeadline(time.Now().Add(connDeadline)); err != nil {
		return
	}
	resp := respond(ctx, conn, h)
	// The handler may be slow; the reply gets its own full write window.
	if err := conn.SetWriteDeadline(time.Now().Add(connDeadline)); err != nil {
		return
	}
	_ = json.NewEncoder(conn).Encode(resp)
}

func codeResponse(code Code, format string, args ...any) Response {
	return ErrorResponse(&Error{Code: code, Message: fmt.Sprintf(format, args...)})
}

func respond(ctx context.Context, conn net.Conn, h Handler) Response {
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return codeResponse(CodeInvalid, "read request: %v", err)
	}
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return codeResponse(CodeInvalid, "malformed request: %v", err)
	}
	if req.Version != Version {
		return codeResponse(CodeVersionMismatch, "protocol version %d, want %d", req.Version, Version)
	}
	if !req.Action.IsValid() {
		return codeResponse(CodeInvalid, "unknown action %q", req.Action)
	}
	return h.Handle(ctx, req)
}
