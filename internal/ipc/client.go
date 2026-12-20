package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"
)

// DefaultTimeout bounds a whole client exchange.
const DefaultTimeout = 3 * time.Second

// ErrDaemonNotRunning means nothing is listening on the socket.
var ErrDaemonNotRunning = errors.New("daemon not running")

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
		return Response{}, fmt.Errorf("%w: %v", ErrDaemonNotRunning, err)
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
