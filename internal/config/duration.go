package config

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

// ErrBadDuration is wrapped by every ParseDuration failure so callers can
// prefix the flag name and still match with errors.Is.
var ErrBadDuration = errors.New("not a length; try 40m")

// ParseDuration parses a Go-style duration ("40m", "1h30m", "90s") or a bare
// whole number meaning minutes ("40"). Zero, negative and unparseable values
// are rejected.
func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	d, ok := parseLength(s)
	if !ok || d <= 0 {
		return 0, ErrBadDuration
	}
	return d, nil
}

func parseLength(s string) (time.Duration, bool) {
	if minutes, err := strconv.ParseInt(s, 10, 64); err == nil {
		if minutes > math.MaxInt64/int64(time.Minute) || minutes < math.MinInt64/int64(time.Minute) {
			return 0, false
		}
		return time.Duration(minutes) * time.Minute, true
	}
	d, err := time.ParseDuration(s)
	return d, err == nil
}
