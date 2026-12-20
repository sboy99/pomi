package clock_test

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

var start = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestFakeWaitersFireInDeadlineOrder(t *testing.T) {
	f := clock.NewFake(start)
	late := f.After(10 * time.Second)
	early := f.After(5 * time.Second)

	f.Advance(10 * time.Second)

	if got := <-early; !got.Equal(start.Add(5 * time.Second)) {
		t.Fatalf("early fired with %v", got)
	}
	if got := <-late; !got.Equal(start.Add(10 * time.Second)) {
		t.Fatalf("late fired with %v", got)
	}
}

func TestFakeDeliversInDeadlineOrderAcrossAdvances(t *testing.T) {
	f := clock.NewFake(start)
	a := f.After(3 * time.Second)
	b := f.After(7 * time.Second)

	f.Advance(4 * time.Second)

	select {
	case <-a:
	default:
		t.Fatal("a should have fired")
	}
	select {
	case <-b:
		t.Fatal("b fired early")
	default:
	}
	f.Advance(3 * time.Second)
	select {
	case <-b:
	default:
		t.Fatal("b should have fired")
	}
}

func TestFakeNowMovesOnlyOnAdvance(t *testing.T) {
	f := clock.NewFake(start)
	if !f.Now().Equal(start) {
		t.Fatalf("Now = %v", f.Now())
	}
	f.Advance(time.Minute)
	if !f.Now().Equal(start.Add(time.Minute)) {
		t.Fatalf("Now after advance = %v", f.Now())
	}
}

func TestFakeAfterNonPositiveFiresAtOnce(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		f := clock.NewFake(start)
		ch := f.After(d)
		if cap(ch) != 1 {
			t.Fatalf("cap = %d", cap(ch))
		}
		select {
		case got := <-ch:
			if !got.Equal(start) {
				t.Fatalf("got %v", got)
			}
		default:
			t.Fatalf("After(%v) did not fire", d)
		}
	}
}

func TestFakeFiringNeverBlocksWhenUnread(t *testing.T) {
	f := clock.NewFake(start)
	ch := f.After(time.Second)
	f.Advance(time.Second)
	f.Advance(time.Second)
	if got := <-ch; !got.Equal(start.Add(time.Second)) {
		t.Fatalf("got %v", got)
	}
}

func TestFakeBlockUntilReturnsOnceRegistered(_ *testing.T) {
	f := clock.NewFake(start)
	done := make(chan struct{})
	go func() {
		f.BlockUntil(2)
		close(done)
	}()
	f.After(time.Second)
	f.After(time.Second)
	<-done
}

func TestFakeConcurrentAfterAndAdvance(_ *testing.T) {
	f := clock.NewFake(start)
	done := make(chan struct{})
	go func() {
		for range 100 {
			f.Advance(time.Millisecond)
		}
		close(done)
	}()
	for range 100 {
		f.After(time.Millisecond)
	}
	<-done
}
