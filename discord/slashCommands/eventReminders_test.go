package slashCommands

import (
	"strings"
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
)

func TestEventReminderCommands(t *testing.T) {
	fake := discordtest.New(t)
	// Each step starts with the previous one's setting.
	for _, step := range []struct {
		// Runs the disable command if empty
		input     string
		wantReply string
		wantTime  time.Duration
	}{
		{"soon", "Couldn't parse time value `soon`", 0},
		{"4 minutes", "between 5 minutes and 31 days", 0},
		{"90 minutes", "90 minutes before it starts", 90 * time.Minute},
		{"5 weeks", "between 5 minutes and 31 days", 90 * time.Minute},
		{"1 day", "1 day before it starts", 24 * time.Hour},
		{"", "Event reminders are off.", 0},
	} {
		fake.Requests = nil
		if step.input == "" {
			DisableEventReminders.Handler(fake.Session, discordtest.Command(discordtest.UserId))
		} else {
			EnableEventReminders.Handler(fake.Session, discordtest.Command(
				discordtest.UserId, discordtest.StringOption("time-before", step.input)))
		}
		responses := fake.Responses(t)
		if len(responses) != 1 || !strings.Contains(responses[0].Content, step.wantReply) {
			t.Errorf("Responses = %v, want one containing %q", responses, step.wantReply)
		}
		got, err := db.GetEventReminderTime(discordtest.ServerId)
		if err != nil || got != step.wantTime {
			t.Errorf("After %q the time is %v, %v, want %v", step.input, got, err, step.wantTime)
		}
	}
}
