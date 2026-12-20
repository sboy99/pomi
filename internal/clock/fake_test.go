package clock

import (
	"testing"
	"time"
)

var epoch = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

type firing struct {
	id  int
	now time.Time
}

// collect launches a consumer per timer that records each firing and the
// clock's Now() at the moment it was handled.
func collect(f *Fake, ds []time.Duration, out chan<- firing) []Timer {
	timers := make([]Timer, len(ds))
	for i, d := range ds {
		timers[i] = f.NewTimer(d)
		go func(id int, tm Timer) {
			<-tm.C()
			out <- firing{id, f.Now()}
		}(i, timers[i])
	}
	return timers
}

func TestFakeFiresTimersInDeadlineOrder(t *testing.T) {
	tests := []struct {
		name    string
		timers  []time.Duration
		advance time.Duration
		want    []firing
	}{
		{"single timer", []time.Duration{5 * time.Second}, 10 * time.Second,
			[]firing{{0, epoch.Add(5 * time.Second)}}},
		{"out of arming order", []time.Duration{30 * time.Second, 10 * time.Second, 20 * time.Second}, time.Minute,
			[]firing{{1, epoch.Add(10 * time.Second)}, {2, epoch.Add(20 * time.Second)}, {0, epoch.Add(30 * time.Second)}}},
		{"only due timers fire", []time.Duration{5 * time.Second, 50 * time.Second}, 10 * time.Second,
			[]firing{{0, epoch.Add(5 * time.Second)}}},
		{"exact deadline fires", []time.Duration{10 * time.Second}, 10 * time.Second,
			[]firing{{0, epoch.Add(10 * time.Second)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFake(epoch)
			out := make(chan firing, len(tt.timers))
			collect(f, tt.timers, out)

			f.Advance(tt.advance)

			for i, w := range tt.want {
				select {
				case got := <-out:
					if got != w {
						t.Fatalf("firing %d = %+v, want %+v", i, got, w)
					}
				case <-time.After(2 * time.Second):
					t.Fatalf("firing %d never happened, want %+v", i, w)
				}
			}
			if got, want := f.Now(), epoch.Add(tt.advance); !got.Equal(want) {
				t.Errorf("Now() = %v, want %v", got, want)
			}
		})
	}
}

func TestFakeStoppedTimerNeverFires(t *testing.T) {
	tests := []struct {
		name      string
		stopFirst bool
		wantStop  bool
	}{
		{"stop before deadline", false, true},
		{"stop after firing reports false", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFake(epoch)
			tm := f.NewTimer(time.Second)
			if tt.stopFirst {
				f.Advance(2 * time.Second)
				<-tm.C()
			}

			got := tm.Stop()
			f.Advance(time.Minute)

			if got != tt.wantStop {
				t.Errorf("Stop() = %v, want %v", got, tt.wantStop)
			}
			select {
			case <-tm.C():
				t.Error("stopped timer fired")
			default:
			}
		})
	}
}

func TestFakeBlockUntil(t *testing.T) {
	tests := []struct {
		name  string
		arm   int
		stop  int
		block int
	}{
		{"already armed returns immediately", 2, 0, 2},
		{"zero returns immediately", 0, 0, 0},
		{"stopped timers not counted", 3, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFake(epoch)
			for i := 0; i < tt.arm; i++ {
				tm := f.NewTimer(time.Hour)
				if i < tt.stop {
					tm.Stop()
				}
			}

			assertReturns(t, func() { f.BlockUntil(tt.block) })
		})
	}
}

func TestFakeBlockUntilWaitsForArming(t *testing.T) {
	f := NewFake(epoch)
	done := make(chan struct{})
	go func() { f.BlockUntil(2); close(done) }()

	f.NewTimer(time.Hour)
	select {
	case <-done:
		t.Fatal("BlockUntil(2) returned with 1 timer armed")
	case <-time.After(20 * time.Millisecond):
	}
	f.NewTimer(time.Hour)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("BlockUntil(2) did not return after 2 timers armed")
	}
}

func TestFakeBlockUntilNotCountingStoppedTimer(t *testing.T) {
	f := NewFake(epoch)
	tm := f.NewTimer(time.Hour)
	done := make(chan struct{})
	go func() { f.BlockUntil(1); close(done) }()
	tm.Stop()

	select {
	case <-done:
		t.Fatal("BlockUntil(1) returned though the only timer was stopped")
	case <-time.After(20 * time.Millisecond):
	}
	f.NewTimer(time.Hour)
	assertReturns(t, func() { <-done })
}

func TestFakeFiredTimerNoLongerArmed(t *testing.T) {
	f := NewFake(epoch)
	f.NewTimer(time.Second)
	f.Advance(time.Second)

	done := make(chan struct{})
	go func() { f.BlockUntil(1); close(done) }()
	select {
	case <-done:
		t.Fatal("fired timer still counted by BlockUntil")
	case <-time.After(20 * time.Millisecond):
	}
	f.NewTimer(time.Hour)
	assertReturns(t, func() { <-done })
}

func assertReturns(t *testing.T, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { fn(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("call did not return")
	}
}

func TestFakeSingleAdvanceCrossesRearmingConsumer(t *testing.T) {
	f := NewFake(epoch)
	out := make(chan time.Time, 3)
	go func() {
		for i := 0; i < 3; i++ {
			tm := f.NewTimer(10 * time.Second)
			<-tm.C()
			out <- f.Now()
		}
	}()
	f.BlockUntil(1)

	f.Advance(30 * time.Second)

	for i := 1; i <= 3; i++ {
		select {
		case got := <-out:
			if want := epoch.Add(time.Duration(i) * 10 * time.Second); !got.Equal(want) {
				t.Fatalf("firing %d at %v, want %v", i, got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("firing %d never happened", i)
		}
	}
}
