package ipc

import (
	"os"
	"path/filepath"
)

// EnvSocket names the environment variable that overrides the socket path.
const EnvSocket = "POMI_SOCKET"

const (
	socketName = "pomi.sock"
	lockName   = "pomi.lock"
)

// SocketPath returns the daemon socket path: $POMI_SOCKET when set, else
// pomi.sock in the temp dir.
func SocketPath() string {
	if p := os.Getenv(EnvSocket); p != "" {
		return p
	}
	return filepath.Join(os.TempDir(), socketName)
}

// LockPath returns the daemon lock path, pomi.lock beside the socket.
func LockPath() string { return filepath.Join(filepath.Dir(SocketPath()), lockName) }
