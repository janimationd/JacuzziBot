package handlers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
	"github.com/janimationd/JacuzziBot/discord/session"
	"github.com/janimationd/JacuzziBot/discord/slashCommands"
)

func submitPrediction() {
	predictionCreateSubmitHandler(session.Handle, discordtest.Modal(
		discordtest.UserId, slashCommands.CreatePredictionModalId, "Question?", "Yes\nNo", "1 day", "2 days"))
}

func expectResponse(t *testing.T, fake *discordtest.FakeDiscord, want string) {
	t.Helper()
	responses := fake.Responses(t)
	if len(responses) != 1 || !strings.Contains(responses[0].Content, want) {
		t.Errorf("Responses = %v, want one containing %q", responses, want)
	}
}

func expectEventCount(t *testing.T, want int) {
	t.Helper()
	events, err := db.GetAllEvents("")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != want {
		t.Errorf("%d events are scheduled, want %d", len(events), want)
	}
}

func TestCreatePrediction(t *testing.T) {
	fake := discordtest.New(t)
	if _, err := db.SetUserTimezone(discordtest.ServerId, discordtest.UserId, "UTC"); err != nil {
		t.Fatal(err)
	}

	submitPrediction()

	expectResponse(t, fake, "Success!")
	expectEventCount(t, 2)
	prediction, err := db.GetPrediction(discordtest.ServerId, 1)
	if err != nil {
		t.Fatal(err)
	}
	if prediction.MessageId != discordtest.MessageId {
		t.Errorf("MessageId = %q, want %q", prediction.MessageId, discordtest.MessageId)
	}
}

func TestCreatePredictionUndoesEverythingWhenStoringFails(t *testing.T) {
	fake := discordtest.New(t)
	if _, err := db.SetUserTimezone(discordtest.ServerId, discordtest.UserId, "UTC"); err != nil {
		t.Fatal(err)
	}
	// The prediction is stored right after its message is sent.
	fake.OnMessageSent = func() { discordtest.BreakServerDb(t) }

	submitPrediction()

	expectResponse(t, fake, "Couldn't store prediction")
	expectEventCount(t, 0)
	deleted := fake.Paths(http.MethodDelete)
	if len(deleted) != 1 || !strings.HasSuffix(deleted[0], "/messages/"+discordtest.MessageId) {
		t.Errorf("Deleted = %q, want only the prediction's message", deleted)
	}
}

func TestCreatePredictionRespondsWhenUserLookupFails(t *testing.T) {
	t.Run("command", func(t *testing.T) {
		fake := discordtest.New(t)
		discordtest.BreakServerDb(t)
		slashCommands.CreatePrediction.Handler(session.Handle, discordtest.Command(discordtest.UserId))
		expectResponse(t, fake, "Couldn't fetch user")
	})
	t.Run("modal", func(t *testing.T) {
		fake := discordtest.New(t)
		discordtest.BreakServerDb(t)
		submitPrediction()
		expectResponse(t, fake, "Couldn't fetch user")
	})
}
