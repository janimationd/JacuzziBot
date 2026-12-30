package scheduler

import (
	"os"
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/models"
)

var testNow = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// Schedule an event that's due now, whose handler calls fn. Returns a counter of how often it was handled.
func addDueEvent(t *testing.T, id string, interval time.Duration, fn func()) *int {
	t.Helper()
	count := 0
	event := &models.ScheduledEvent{ID: id, NextTime: testNow, Interval: interval, Handler: id}
	err := RegisterEventAndHandler(event, func(*models.ScheduledEvent, time.Time) bool {
		count++
		if fn != nil {
			fn()
		}
		return false
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	return &count
}

// Pass a zero time if the event shouldn't exist.
func checkNextTime(t *testing.T, id string, want time.Time) {
	t.Helper()
	event, err := db.GetEvent(id)
	if err != nil {
		t.Fatal(err)
	}
	if want.IsZero() {
		if event != nil {
			t.Errorf("Event %s is at %s, want it gone", id, event.NextTime)
		}
	} else if event == nil || !event.NextTime.Equal(want) {
		t.Errorf("Event %s = %+v, want it at %s", id, event, want)
	}
}

func setUp(t *testing.T) {
	t.Helper()
	// Run in a temporary directory, so we can't touch the real databases.
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}
	eventRegistry = map[string]models.EventHandler{}
}

func TestCheckEvents(t *testing.T) {
	setUp(t)
	recurring := addDueEvent(t, "recurring", time.Hour, nil)
	oneOff := addDueEvent(t, "one-off", 0, nil)

	checkEvents(testNow.Add(-time.Second))
	if *recurring != 0 || *oneOff != 0 {
		t.Error("Events were handled too early")
	}
	checkEvents(testNow)
	checkEvents(testNow.Add(time.Second))
	if *recurring != 1 || *oneOff != 1 {
		t.Errorf("Handled %d and %d times, want once each", *recurring, *oneOff)
	}
	checkNextTime(t, "recurring", testNow.Add(time.Hour))
	checkNextTime(t, "one-off", time.Time{})
	checkEvents(testNow.Add(time.Hour))
	if *recurring != 2 {
		t.Errorf("Recurring event was handled %d times, want 2", *recurring)
	}
}

func TestLastCheckTimeIsSaved(t *testing.T) {
	setUp(t)
	event := &models.ScheduledEvent{
		ID: "event", NextTime: testNow, Interval: time.Hour, Handler: "event", UsesLastCheckTime: true,
	}
	RegisterEventAndHandler(event, func(*models.ScheduledEvent, time.Time) bool { return false }, true)
	want := testNow.Add(-time.Minute)
	checkEvents(want)
	if got, err := db.GetEvent("event"); err != nil || !got.LastCheckTime.Equal(want) {
		t.Errorf("Event = %+v, %v, want LastCheckTime %s", got, err, want)
	}
}

func TestScheduleChangesWhileHandling(t *testing.T) {
	setUp(t)
	later := testNow.Add(30 * time.Minute)
	reschedule := func(id string) {
		db.ScheduleEvent(&models.ScheduledEvent{ID: id, NextTime: later, Interval: time.Hour, Handler: id}, true)
	}

	// Handlers can change their own event...
	addDueEvent(t, "cancels-itself", time.Hour, func() { db.CancelEvent("cancels-itself") })
	addDueEvent(t, "reschedules-itself", time.Hour, func() { reschedule("reschedules-itself") })
	addDueEvent(t, "one-off-reschedules-itself", 0, func() { reschedule("one-off-reschedules-itself") })
	// ...and other events, including ones that are also due but haven't been handled yet.
	addDueEvent(t, "changes-others", time.Hour, func() {
		db.CancelEvent("z-cancelled")
		reschedule("z-rescheduled")
		reschedule("new")
	})
	cancelled := addDueEvent(t, "z-cancelled", time.Hour, nil)
	rescheduled := addDueEvent(t, "z-rescheduled", time.Hour, nil)

	checkEvents(testNow)

	checkNextTime(t, "cancels-itself", time.Time{})
	checkNextTime(t, "reschedules-itself", later)
	checkNextTime(t, "one-off-reschedules-itself", later)
	checkNextTime(t, "changes-others", testNow.Add(time.Hour))
	checkNextTime(t, "z-cancelled", time.Time{})
	checkNextTime(t, "z-rescheduled", later)
	checkNextTime(t, "new", later)
	if *cancelled != 0 || *rescheduled != 0 {
		t.Errorf("Cancelled event ran %d times and rescheduled one %d times, want 0", *cancelled, *rescheduled)
	}
}
