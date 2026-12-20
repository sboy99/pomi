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
	"time"
)

const (
	connDeadline = 5 * time.Second
	socketMode   = 0o600
)

// Handler handles one request and returns its response.
type Handler interface {
	Handle(ctx context.Context, req Request) Response
}

// Listen binds a Unix socket at path with mode 0600.
func Listen(path string) (net.Listener, error) {
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, socketMode); err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("chmod socket: %w", err)
	}
	return ln, nil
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
	if err := conn.SetDeadline(time.Now().Add(connDeadline)); err != nil {
		return
	}
	resp := respond(ctx, conn, h)
	_ = json.NewEncoder(conn).Encode(resp)
}

func respond(ctx context.Context, conn net.Conn, h Handler) Response {
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return ErrorResponse(&Error{Code: CodeInvalid, Message: "read request: " + err.Error()})
	}
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return ErrorResponse(&Error{Code: CodeInvalid, Message: "malformed request: " + err.Error()})
	}
	if req.Version != Version {
		return ErrorResponse(&Error{Code: CodeVersionMismatch,
			Message: fmt.Sprintf("protocol version %d, want %d", req.Version, Version)})
	}
	if !req.Action.IsValid() {
		return ErrorResponse(&Error{Code: CodeInvalid, Message: fmt.Sprintf("unknown action %q", req.Action)})
	}
	return h.Handle(ctx, req)
}
