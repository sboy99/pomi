package daemon

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

const (
	// SpawnPollInterval is how often a freshly started daemon is pinged.
	SpawnPollInterval = 50 * time.Millisecond
	// SpawnTimeout is how long to wait for a freshly started daemon to answer.
	SpawnTimeout = 3 * time.Second
)

// Subcommands of the pomi binary that run the daemon.
const (
	daemonCommand    = "daemon"
	daemonRunCommand = "run"
)

// ErrSpawnTimeout means the daemon was started but never answered a ping.
var ErrSpawnTimeout = errors.New("daemon did not become ready in time")

// Spawner makes sure a daemon is answering, starting one if needed.
// Ping, Start and Sleep are injectable so tests never start a process.
type Spawner struct {
	Ping  func() error
	Start func() error
	Sleep func(time.Duration)
}

// EnsureRunning pings; if nobody answers it starts the daemon once, then
// pings every SpawnPollInterval for up to SpawnTimeout.
func (s Spawner) EnsureRunning() error {
	if s.Ping() == nil {
		return nil
	}
	if err := s.Start(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}
	for waited := time.Duration(0); waited < SpawnTimeout; waited += SpawnPollInterval {
		s.Sleep(SpawnPollInterval)
		if s.Ping() == nil {
			return nil
		}
	}
	return ErrSpawnTimeout
}

// StartDetached runs `<exe> daemon run` in a new session with stdio on
// /dev/null, and does not wait for it.
func StartDetached(exe string) error {
	cmd := exec.Command(exe, daemonCommand, daemonRunCommand)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// NewSpawner wires a Spawner to the real world: ping through ping, start
// exe detached, sleep with time.Sleep.
func NewSpawner(ping func() error, exe string) Spawner {
	return Spawner{
		Ping:  ping,
		Start: func() error { return StartDetached(exe) },
		Sleep: time.Sleep,
	}
}
