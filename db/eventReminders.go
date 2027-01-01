package db

import (
	"fmt"
	"log"
	"time"

	"github.com/janimationd/JacuzziBot/models"
	bolt "go.etcd.io/bbolt"
)

var eventReminderSettingsTable = table[models.EventReminderSettings]{
	bucketName: "EventReminderSettings", noun: "event reminder settings",
}
var eventReminderSettingsKey = []byte("settings")

var eventReminderTable = table[models.EventReminder]{bucketName: "EventReminders", noun: "event reminder"}

// The start time is included so that people get reminded again if the event is rescheduled, and about every occurrence
// of a repeating event.
func eventReminderKey(eventId string, startTime time.Time) []byte {
	return fmt.Appendf(nil, "%s|%d", eventId, startTime.Unix())
}

// Set how long before an event to remind people. Zero disables reminders.
func SetEventReminderTime(serverId string, timeBefore time.Duration) error {
	err := updateServer(serverId, func(tx *bolt.Tx) error {
		return eventReminderSettingsTable.put(tx, eventReminderSettingsKey,
			&models.EventReminderSettings{TimeBefore: timeBefore})
	})
	if err != nil {
		log.Printf("Couldn't change event reminder settings of server %s: %s\n", serverId, err.Error())
	}
	return err
}

// Get how long before an event to remind people. Zero if reminders are disabled.
func GetEventReminderTime(serverId string) (time.Duration, error) {
	var timeBefore time.Duration
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		settings, err := eventReminderSettingsTable.get(tx, eventReminderSettingsKey)
		if settings != nil {
			timeBefore = settings.TimeBefore
		}
		return err
	})
	return timeBefore, err
}

// Get whether we already started reminding people about this event.
func HasEventReminder(serverId string, eventId string, startTime time.Time) (bool, error) {
	exists := false
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		reminder, err := eventReminderTable.get(tx, eventReminderKey(eventId, startTime))
		exists = reminder != nil
		return err
	})
	return exists, err
}

// Save who needs to be reminded about this event.
func StartEventReminder(serverId string, eventId string, startTime time.Time, userIds []string) error {
	return updateServer(serverId, func(tx *bolt.Tx) error {
		return eventReminderTable.put(tx, eventReminderKey(eventId, startTime),
			&models.EventReminder{StartTime: startTime, RemainingUserIds: userIds})
	})
}

// Get the next user to remind about this event, skipping anyone who opted out. Returns "" if there's nobody left.
//
// The user is marked as reminded before the reminder is sent, because if the bot is stopped in between then it's better
// to miss a reminder than to send it twice.
func TakeNextUserToRemind(serverId string, eventId string, startTime time.Time) (string, error) {
	nextUserId := ""
	err := updateServer(serverId, func(tx *bolt.Tx) error {
		key := eventReminderKey(eventId, startTime)
		reminder, err := eventReminderTable.get(tx, key)
		if err != nil || reminder == nil || len(reminder.RemainingUserIds) == 0 {
			return err
		}
		for nextUserId == "" && len(reminder.RemainingUserIds) > 0 {
			userId := reminder.RemainingUserIds[0]
			reminder.RemainingUserIds = reminder.RemainingUserIds[1:]

			user, err := userTable.get(tx, []byte(userId))
			if err != nil {
				return err
			}
			if user == nil || !user.OptedOutOfEventReminders {
				nextUserId = userId
			}
		}
		return eventReminderTable.put(tx, key, reminder)
	})
	if err != nil {
		return "", err
	}
	return nextUserId, nil
}

// Delete the reminders of events that were supposed to start already.
func DeleteOldEventReminders(serverId string, now time.Time) error {
	return updateServer(serverId, func(tx *bolt.Tx) error {
		return eventReminderTable.forEach(tx, func(key []byte, reminder *models.EventReminder, err error) error {
			if err != nil {
				log.Printf("Deleting invalid event reminder %s: %s\n", key, err.Error())
			} else if reminder.StartTime.After(now) {
				return nil
			}
			return tx.Bucket([]byte(eventReminderTable.bucketName)).Delete(key)
		})
	})
}

// Set whether the user doesn't want to be reminded about the server's events.
func SetOptedOutOfEventReminders(serverId string, userId string, optedOut bool) error {
	_, err := modifyUser(serverId, userId, func(user *models.User) error {
		user.OptedOutOfEventReminders = optedOut
		return nil
	})
	return err
}
