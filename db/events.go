package db

import (
	"bytes"
	"encoding/json"
	"log"
	"regexp"

	"github.com/janimationd/JacuzziBot/models"
	bolt "go.etcd.io/bbolt"
)

// Events are stored in their own database, which is shared by all servers.
const scheduleDatabaseName = "ScheduledEvents"

var eventTable = table[models.ScheduledEvent]{bucketName: "ScheduledEvents", noun: "event"}

// Adds a new event to the schedule. Returns whether the event was added into the schedule or not.
func ScheduleEvent(event *models.ScheduledEvent, overwriteIfPresent bool) (bool, error) {
	event.Init()
	scheduled := false

	err := updateServer(scheduleDatabaseName, func(tx *bolt.Tx) error {
		if !overwriteIfPresent {
			existing, err := eventTable.get(tx, []byte(event.ID))
			if err != nil {
				return err
			}
			if existing != nil {
				return nil
			}
		}
		scheduled = true
		return eventTable.put(tx, []byte(event.ID), event)
	})

	if err != nil {
		log.Printf("Couldn't schedule event %s: %s\n", event.ID, err.Error())
		return false, err
	}
	return scheduled, nil
}

// Get the event with the given ID. Returns nil if it doesn't exist.
func GetEvent(eventId string) (*models.ScheduledEvent, error) {
	var event *models.ScheduledEvent
	err := viewServer(scheduleDatabaseName, func(tx *bolt.Tx) error {
		var err error
		event, err = eventTable.get(tx, []byte(eventId))
		return err
	})
	return event, err
}

// Get all events in the DB, with an optional ID filter.
// The slice will be sorted by event ID (so by event time).
func GetAllEvents(idFilterRegex string) ([]*models.ScheduledEvent, error) {
	idFilter, err := regexp.Compile(idFilterRegex)
	if err != nil {
		return nil, err
	}

	result := make([]*models.ScheduledEvent, 0)
	err = viewServer(scheduleDatabaseName, func(tx *bolt.Tx) error {
		// This loops in order of the keys, so the result is already sorted.
		return eventTable.forEach(tx, func(key []byte, event *models.ScheduledEvent, err error) error {
			if err != nil {
				// Don't fail the whole loop, just log and skip over the broken one.
				log.Printf("Skipping invalid event %s: %s\n", key, err.Error())
			} else if idFilter.Match(key) {
				result = append(result, event)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Save an event after it has been handled, or delete it if it won't happen again. original is what the event looked
// like before it was handled. If it was cancelled or rescheduled since then, that takes precedence and this does
// nothing. Returns whether it was saved.
func SaveHandledEvent(original *models.ScheduledEvent, handled *models.ScheduledEvent) (bool, error) {
	saved := false
	err := updateServer(scheduleDatabaseName, func(tx *bolt.Tx) error {
		key := []byte(original.ID)
		current, err := eventTable.get(tx, key)
		if err != nil || current == nil {
			return err
		}
		unchanged, err := eventsEqual(original, current)
		if err != nil || !unchanged {
			return err
		}

		saved = true
		if handled.IsDone() {
			return tx.Bucket([]byte(eventTable.bucketName)).Delete(key)
		}
		return eventTable.put(tx, key, handled)
	})
	return saved && err == nil, err
}

// Compare them by their stored form, since times can be equal without being identical.
func eventsEqual(a *models.ScheduledEvent, b *models.ScheduledEvent) (bool, error) {
	aBytes, err := json.Marshal(a)
	if err != nil {
		return false, err
	}
	bBytes, err := json.Marshal(b)
	if err != nil {
		return false, err
	}
	return bytes.Equal(aBytes, bBytes), nil
}

// Cancel an event based on its ID. Returns whether the event was cancelled. If false, assume the event didn't exist.
func CancelEvent(eventId string) bool {
	cancelled := false
	err := updateServer(scheduleDatabaseName, func(tx *bolt.Tx) error {
		event, err := eventTable.get(tx, []byte(eventId))
		if err != nil || event == nil {
			return err
		}
		cancelled = true
		return tx.Bucket([]byte(eventTable.bucketName)).Delete([]byte(eventId))
	})
	if err != nil {
		log.Printf("Couldn't cancel event %s: %s\n", eventId, err.Error())
		return false
	}
	return cancelled
}
