package utils

import (
	"testing"
	"time"
)

func TestFormatUITime(t *testing.T) {
	winter := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	summer := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		timezone string
		time     time.Time
		want     string
	}{
		{"America/Los_Angeles", winter, "2026-12-30 04:00:00 PST"},
		{"America/Los_Angeles", summer, "2026-07-01 05:00:00 PDT"},
		{"Europe/Paris", winter, "2026-12-30 13:00:00 CET"},
		{"UTC", winter, "2026-12-30 12:00:00 UTC"},
		// These don't have short names
		{"America/Sao_Paulo", winter, "2026-12-30 09:00:00 UTC-03:00"},
		{"Asia/Kathmandu", winter, "2026-12-30 17:45:00 UTC+05:45"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			timezone, err := time.LoadLocation(test.timezone)
			if err != nil {
				t.Fatal(err)
			}
			if got := FormatUITime(test.time.In(timezone)); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}

	// Times loaded from the database can have an offset without a name.
	unnamed := winter.In(time.FixedZone("", -8*60*60))
	if got, want := FormatUITime(unnamed), "2026-12-30 04:00:00 UTC-08:00"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
