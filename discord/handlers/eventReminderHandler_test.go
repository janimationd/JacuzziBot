package handlers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
	"github.com/janimationd/JacuzziBot/workflows"
)

func TestOptOutOfEventReminders(t *testing.T) {
	fake := discordtest.New(t)
	content := "Original message"
	for _, step := range []struct {
		clickedId   string
		optedOut    bool
		nextId      string
		nextStyle   discordgo.ButtonStyle
		wantContent string
	}{
		{workflows.EventReminderOptOutButtonId, true, workflows.EventReminderOptInButtonId, discordgo.SuccessButton,
			"Original message\n-# You've opted out of event reminders from this server."},
		{workflows.EventReminderOptInButtonId, false, workflows.EventReminderOptOutButtonId, discordgo.DangerButton,
			"Original message"},
	} {
		fake.Requests = nil
		click := discordtest.InDirectMessage(
			discordtest.Button(discordtest.UserId, step.clickedId+"|"+discordtest.ServerId))
		click.Message.Content = content
		DirectMessageButtons[step.clickedId](fake.Session, click)

		user, err := db.GetUser(discordtest.ServerId, discordtest.UserId)
		if err != nil {
			t.Fatal(err)
		}
		if user.OptedOutOfEventReminders != step.optedOut {
			t.Errorf("Opted out = %t, want %t", user.OptedOutOfEventReminders, step.optedOut)
		}
		responses := fake.Responses(t)
		if len(responses) != 1 || responses[0].Content != step.wantContent {
			t.Fatalf("Responses = %v, want %q", responses, step.wantContent)
		}
		if body := fake.Requests[0].Body; !strings.Contains(body, step.nextId+"|"+discordtest.ServerId) {
			t.Errorf("Response doesn't have the %s button: %s", step.nextId, body)
		}
		if body := fake.Requests[0].Body; !strings.Contains(body, fmt.Sprintf(`"style":%d`, step.nextStyle)) {
			t.Errorf("Button doesn't have style %d: %s", step.nextStyle, body)
		}
		content = responses[0].Content
	}
}
