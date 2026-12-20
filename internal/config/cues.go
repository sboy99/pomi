package config

import "time"

const defaultWarningLead = 30 * time.Second

// parseWarningLead accepts 0 (disabled) and any duration up to 24h. It may be
// longer than a phase; the cue schedule skips a warning that cannot fit.
func parseWarningLead(raw string) (time.Duration, error) {
	if raw == "" {
		return defaultWarningLead, nil
	}
	if raw == "0" {
		return 0, nil
	}
	if bareNumber.MatchString(raw) {
		return 0, fieldErrorf(FieldWarningLead, "%q has no unit, did you mean %ss?", raw, raw)
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fieldErrorf(FieldWarningLead, "%q is not a duration like 30s or 1m (0 disables)", raw)
	}
	if d < 0 || d > maxDuration {
		return 0, fieldErrorf(FieldWarningLead, "%q must be 0 or more and at most %s", raw, maxDurationText)
	}
	return d, nil
}
