package events

import (
	"log"
	"sync"
	"time"

	"github.com/janimationd/JacuzziBot/discord/session"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/workflows"
)

// Every minute, check if any Discord events are starting soon and remind the people who are interested in them.
//
// We check what Discord says every time, instead of scheduling a reminder whenever a Discord event is created, because
// this way we can't miss any changes to them (e.g. if they're rescheduled while the bot is shut down).
var EventReminderChecker = models.ScheduledEvent{
	ID:                  "EventReminderChecker",
	Interval:            1 * time.Minute,
	Handler:             "EventReminderCheckerHandler",
	RestartGapTolerance: 2 * time.Minute,
}

var sendingEventReminders sync.Mutex

func EventReminderCheckerHandler(_ *models.ScheduledEvent, now time.Time) bool {
	if session.Handle == nil {
		log.Println("Discord session is nil, not sending event reminders.")
		return false
	}
	// Reminding a lot of people takes a while, so do it in the background to not delay the rest of the schedule.
	if !sendingEventReminders.TryLock() {
		log.Println("Still sending the previous event reminders.")
		return false
	}
	go func() {
		defer sendingEventReminders.Unlock()
		workflows.SendEventReminders(session.Handle, now)
	}()
	return false
}
