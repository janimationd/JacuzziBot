package db

import (
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/models"
)

func TestScheduleAndCancelEvents(t *testing.T) {
	useTempDb(t)
	first, second := time.Now().Add(time.Hour), time.Now().Add(2*time.Hour)
	schedule := func(id string, nextTime time.Time, overwrite bool, want bool) {
		t.Helper()
		scheduled, err := ScheduleEvent(&models.ScheduledEvent{ID: id, NextTime: nextTime}, overwrite)
		if err != nil || scheduled != want {
			t.Errorf("Scheduled = %t, %v, want %t", scheduled, err, want)
		}
	}
	checkTime := func(id string, want time.Time) {
		t.Helper()
		if event, err := GetEvent(id); err != nil || event == nil || !event.NextTime.Equal(want) {
			t.Errorf("Event = %+v, %v, want it at %s", event, err, want)
		}
	}

	if event, err := GetEvent("b-1"); err != nil || event != nil {
		t.Errorf("Event = %+v, %v, want none", event, err)
	}
	schedule("b-1", first, false, true)
	schedule("b-1", second, false, false)
	checkTime("b-1", first)
	schedule("b-1", second, true, true)
	checkTime("b-1", second)

	schedule("a-1", first, true, true)
	schedule("b-0", first, true, true)
	events, err := GetAllEvents("^b-")
	if err != nil || len(events) != 2 || events[0].ID != "b-0" || events[1].ID != "b-1" {
		t.Errorf("Events = %+v, %v, want b-0 and then b-1", events, err)
	}
	if _, err := GetAllEvents("("); err == nil {
		t.Error("An invalid filter should fail")
	}

	if !CancelEvent("b-1") || CancelEvent("b-1") {
		t.Error("Cancelling should work exactly once")
	}
}
