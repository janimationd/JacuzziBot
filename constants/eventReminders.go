package constants

import "time"

// The limits on how long before an event its reminders can be sent
const MinEventReminderTime = 5 * time.Minute
const MaxEventReminderTime = 31 * 24 * time.Hour
