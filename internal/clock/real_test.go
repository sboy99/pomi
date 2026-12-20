package clock_test

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/clock"
)

func TestRealNowIsCurrentAndAfterNonPositiveFires(t *testing.T) {
	var c clock.Clock = clock.NewReal()
	before := time.Now()
	got := c.Now()
	if got.Before(before) || got.After(time.Now()) {
		t.Fatalf("Now %v outside bounds", got)
	}
	select {
	case <-c.After(0):
	case <-time.After(5 * time.Second):
		t.Fatal("After(0) did not fire")
	}
}
