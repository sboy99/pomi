package ipc_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sboy99/pomi/internal/ipc"
)

func TestSocketPathHonoursEnv(t *testing.T) {
	t.Setenv(ipc.EnvSocket, "/custom/dir/x.sock")
	if got := ipc.SocketPath(); got != "/custom/dir/x.sock" {
		t.Fatalf("SocketPath = %q", got)
	}
	if got, want := ipc.LockPath(), "/custom/dir/pomi.lock"; got != want {
		t.Fatalf("LockPath = %q, want %q", got, want)
	}
}

func TestSocketPathDefaultsToTempDir(t *testing.T) {
	t.Setenv(ipc.EnvSocket, "")
	if got, want := ipc.SocketPath(), filepath.Join(os.TempDir(), "pomi.sock"); got != want {
		t.Fatalf("SocketPath = %q, want %q", got, want)
	}
	if got, want := ipc.LockPath(), filepath.Join(os.TempDir(), "pomi.lock"); got != want {
		t.Fatalf("LockPath = %q, want %q", got, want)
	}
}
