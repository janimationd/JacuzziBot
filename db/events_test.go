package db

import (
	"fmt"
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/models"
	"go.etcd.io/bbolt"
)

// Handlers can schedule new events while we loop, and finished events get deleted. Neither should cause other events
// to be skipped or handled twice.
func TestForEachScheduledEventAllowsChangesWhileLooping(t *testing.T) {
	useTempDb(t)
	const numEvents = 200
	when := time.Now().Add(time.Hour)

	// Create them all in one transaction for speed.
	db, err := getDb(scheduleDatabaseName)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Update(func(tx *bbolt.Tx) error {
		for i := range numEvents {
			event := &models.ScheduledEvent{ID: fmt.Sprintf("event-%03d", i), NextTime: when}
			if _, err := ScheduleEvent(event, true, tx); err != nil {
				return err
			}
		}
		return nil
	})
	db.Close()
	if err != nil {
		t.Fatal(err)
	}

	visits := map[string]int{}
	err = ForEachScheduledEvent(func(event *models.ScheduledEvent, tx *bbolt.Tx) (EventOperationResult, error) {
		visits[event.ID]++
		if event.ID == "event-000" {
			// Add new events throughout the part of the bucket that we haven't looped over yet.
			for i := 50; i < numEvents; i += 50 {
				newEvent := &models.ScheduledEvent{ID: fmt.Sprintf("event-%03d-new", i), NextTime: when}
				if _, err := ScheduleEvent(newEvent, true, tx); err != nil {
					return DoNothing, err
				}
			}
		}
		return DeleteEvent, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := range numEvents {
		id := fmt.Sprintf("event-%03d", i)
		if visits[id] != 1 {
			t.Errorf("Event %s was visited %d times, want 1", id, visits[id])
		}
	}
	remaining, err := GetAllEvents("")
	if err != nil {
		t.Fatal(err)
	}
	// The newly scheduled events wait for the next loop.
	if len(remaining) != 3 {
		t.Errorf("%d events remain, want only the 3 new ones", len(remaining))
	}
}
