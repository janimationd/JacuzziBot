package models

import (
	"time"
)

// A server's settings for reminding people about its Discord events. Not to be confused with our own ScheduledEvent.
type EventReminderSettings struct {
	// How long before an event starts to remind people. Zero if reminders are disabled.
	TimeBefore time.Duration
}

// Keeps track of who still needs to be reminded about a Discord event. This is kept after everyone was reminded, until
// the event starts, so that nobody gets reminded again.
type EventReminder struct {
	StartTime time.Time
	// The IDs of the users who were interested when the reminders started being sent, and haven't been handled yet.
	RemainingUserIds []string
}
