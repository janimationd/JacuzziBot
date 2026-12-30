package models

import (
	"testing"
	"time"

	"go.etcd.io/bbolt"
)

func TestCheckAndHandleAfterRestart(t *testing.T) {
	const day = 24 * time.Hour
	scheduled := time.Date(2026, 9, 5, 21, 30, 0, 0, time.UTC)

	tests := []struct {
		name         string
		now          time.Time
		wantHandled  bool
		wantNextTime time.Time
	}{
		{"not due yet", scheduled.Add(-time.Minute), false, scheduled},
		{"on time", scheduled, true, scheduled.Add(day)},
		{"late but within tolerance", scheduled.Add(30 * time.Minute), true, scheduled.Add(day)},
		{"too late today", scheduled.Add(2 * time.Hour), false, scheduled.Add(day)},
		{"exactly on a later occurrence", scheduled.Add(3 * day), false, scheduled.Add(4 * day)},
		{"offline for months", time.Date(2026, 12, 30, 4, 48, 0, 0, time.UTC), false,
			time.Date(2026, 12, 30, 21, 30, 0, 0, time.UTC)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := &ScheduledEvent{
				ID: "test", NextTime: scheduled, Interval: day, RestartGapTolerance: time.Hour,
			}
			handled := false
			event.CheckAndHandle(func(*ScheduledEvent, time.Time, *bbolt.Tx) bool {
				handled = true
				return false
			}, test.now, nil)

			if handled != test.wantHandled {
				t.Errorf("handled = %t, want %t", handled, test.wantHandled)
			}
			if !event.NextTime.Equal(test.wantNextTime) {
				t.Errorf("NextTime = %s, want %s", event.NextTime, test.wantNextTime)
			}
		})
	}
}
