package clock_test

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

const realFireTimeout = 5 * time.Second

func TestRealNowIsWithinCallBounds(t *testing.T) {
	c := clock.NewReal()
	before := time.Now()
	got := c.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("Now %v outside [%v, %v]", got, before, after)
	}
}

func TestRealAfterNonPositiveFires(t *testing.T) {
	c := clock.NewReal()
	for _, d := range []time.Duration{0, -time.Second} {
		select {
		case <-c.After(d):
		case <-time.After(realFireTimeout):
			t.Fatalf("After(%v) did not fire", d)
		}
	}
}
