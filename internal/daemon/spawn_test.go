package daemon

import (
	"errors"
	"testing"
	"time"
)

type fakeEnv struct {
	pingFailures int // pings that fail before success; -1 means never succeed
	pings        int
	starts       int
	slept        time.Duration
	startErr     error
}

func (f *fakeEnv) spawner() Spawner {
	return Spawner{
		Ping: func() error {
			f.pings++
			if f.pingFailures < 0 || f.pings <= f.pingFailures {
				return errors.New("no answer")
			}
			return nil
		},
		Start: func() error { f.starts++; return f.startErr },
		Sleep: func(d time.Duration) { f.slept += d },
	}
}

func TestEnsureRunningStartsNothingWhenPingSucceeds(t *testing.T) {
	env := &fakeEnv{}

	err := env.spawner().EnsureRunning()

	if err != nil || env.starts != 0 {
		t.Fatalf("err=%v starts=%d, want nil and 0", err, env.starts)
	}
}

func TestEnsureRunningStartsOnceThenWaitsForPing(t *testing.T) {
	env := &fakeEnv{pingFailures: 4}

	err := env.spawner().EnsureRunning()

	if err != nil || env.starts != 1 {
		t.Fatalf("err=%v starts=%d, want nil and 1", err, env.starts)
	}
	if want := 4 * SpawnPollInterval; env.slept != want {
		t.Fatalf("slept %v, want %v", env.slept, want)
	}
}

func TestEnsureRunningGivesUpAfterTimeout(t *testing.T) {
	env := &fakeEnv{pingFailures: -1}

	err := env.spawner().EnsureRunning()

	if !errors.Is(err, ErrSpawnTimeout) {
		t.Fatalf("err=%v, want ErrSpawnTimeout", err)
	}
	if env.starts != 1 || env.slept != SpawnTimeout {
		t.Fatalf("starts=%d slept=%v, want 1 and %v", env.starts, env.slept, SpawnTimeout)
	}
}

func TestEnsureRunningReturnsStartError(t *testing.T) {
	boom := errors.New("exec failed")
	env := &fakeEnv{pingFailures: -1, startErr: boom}

	err := env.spawner().EnsureRunning()

	if !errors.Is(err, boom) {
		t.Fatalf("err=%v, want wrapped start error", err)
	}
}
