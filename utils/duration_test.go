package utils

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	for input, want := range map[string]time.Duration{
		"1 min":        time.Minute,
		"15 minutes":   15 * time.Minute,
		"90 mins":      90 * time.Minute,
		"1 hour":       time.Hour,
		"2 hrs":        2 * time.Hour,
		" 3 Days ":     3 * 24 * time.Hour,
		"1day":         24 * time.Hour,
		"2 wks":        14 * 24 * time.Hour,
		"0 minutes":    0,
		"":             -1,
		"hour":         -1,
		"-5 minutes":   -1,
		"1.5 hours":    -1,
		"1 hour 5 min": -1,
		"5 months":     -1,
		"Jan 5 2027":   -1,
		// These don't fit in a number, or in a duration.
		"99999999999999999999 days": -1,
		"999999999999 weeks":        -1,
	} {
		got, err := ParseDuration(input)
		if want == -1 {
			if err == nil {
				t.Errorf("ParseDuration(%q) = %v, want an error", input, got)
			}
		} else if err != nil || got != want {
			t.Errorf("ParseDuration(%q) = %v, %v, want %v", input, got, err, want)
		}
	}
}
