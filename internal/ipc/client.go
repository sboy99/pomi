package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// DefaultTimeout bounds a whole client exchange.
const DefaultTimeout = 3 * time.Second

// ErrDaemonNotRunning means nothing is listening on the socket.
var ErrDaemonNotRunning = errors.New("daemon not running")

// ErrMissingState means an ok reply that should carry state did not.
var ErrMissingState = errors.New("reply carries no state")

// Client sends one request per connection to the daemon socket.
type Client struct {
	Path    string
	Timeout time.Duration
}

// NewClient returns a Client for the socket at path with the default timeout.
func NewClient(path string) *Client { return &Client{Path: path, Timeout: DefaultTimeout} }

// Do sends req and returns the response. The error is nil only when the
// response is ok; a failed response is returned along with its mapped error.
func (c *Client) Do(req Request) (Response, error) {
	conn, err := net.DialTimeout("unix", c.Path, c.Timeout)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
			return Response{}, fmt.Errorf("%w: %v", ErrDaemonNotRunning, err)
		}
		return Response{}, fmt.Errorf("dial daemon: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(c.Timeout)); err != nil {
		return Response{}, err
	}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return Response{}, fmt.Errorf("send request: %w", err)
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return Response{}, fmt.Errorf("read response: %w", err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, fmt.Errorf("malformed response: %w", err)
	}
	return resp, resp.Err()
}

// Ping reports whether a daemon answers.
func (c *Client) Ping() error {
	_, err := c.Do(NewRequest(ActionPing))
	return err
}

// Start asks the daemon to begin a session and returns its first state.
func (c *Client) Start(s machine.Settings, hush, noNotify bool) (machine.State, error) {
	return c.doState(NewStartRequest(s, hush, noNotify))
}

// Status returns the daemon's session state.
func (c *Client) Status() (machine.State, error) { return c.doState(NewRequest(ActionStatus)) }

// State returns the daemon's session state; it is Status under the view
// controller's name.
func (c *Client) State() (machine.State, error) { return c.Status() }

// Stop ends the session and returns its final state.
func (c *Client) Stop() (machine.State, error) { return c.doState(NewRequest(ActionStop)) }

// Pause freezes the running phase.
func (c *Client) Pause() error { return c.doNoState(ActionPause) }

// Resume continues a paused phase.
func (c *Client) Resume() error { return c.doNoState(ActionResume) }

// Skip ends the current phase early.
func (c *Client) Skip() error { return c.doNoState(ActionSkip) }

// Shutdown asks the daemon to exit.
func (c *Client) Shutdown() error { return c.doNoState(ActionShutdown) }

func (c *Client) doNoState(a Action) error {
	_, err := c.Do(NewRequest(a))
	return err
}

func (c *Client) doState(req Request) (machine.State, error) {
	resp, err := c.Do(req)
	if err != nil {
		return machine.State{}, err
	}
	if resp.State == nil {
		return machine.State{}, ErrMissingState
	}
	return *resp.State, nil
}
