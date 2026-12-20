package clock

import (
	"testing"
	"time"
)

func TestRealNowIsCurrent(t *testing.T) {
	before := time.Now()

	got := Real{}.Now()

	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("Now() = %v, want between %v and now", got, before)
	}
}

func TestRealTimer(t *testing.T) {
	tests := []struct {
		name     string
		d        time.Duration
		stop     bool
		wantFire bool
	}{
		{"fires after duration", time.Millisecond, false, true},
		{"stopped does not fire", 50 * time.Millisecond, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := Real{}.NewTimer(tt.d)
			if tt.stop {
				tm.Stop()
			}

			var fired bool
			select {
			case <-tm.C():
				fired = true
			case <-time.After(150 * time.Millisecond):
			}

			if fired != tt.wantFire {
				t.Errorf("fired = %v, want %v", fired, tt.wantFire)
			}
		})
	}
}
