package handlers

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/session"
	"github.com/janimationd/JacuzziBot/discord/slashCommands"
)

const testServerId, testChannelId, testUserId = "test-server", "test-channel", "test-user"

// Stands in for Discord, so that nothing is sent over the network.
type fakeDiscord struct {
	// Called when a channel message is sent
	onMessageSent func()
	// The bodies of the interaction responses
	responses []string
	// The paths of the deleted messages
	deleted []string
}

func (this *fakeDiscord) RoundTrip(request *http.Request) (*http.Response, error) {
	body := ""
	if request.Body != nil {
		bytes, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		body = string(bytes)
	}

	switch {
	case strings.HasSuffix(request.URL.Path, "/callback"):
		this.responses = append(this.responses, body)
	case request.Method == http.MethodDelete:
		this.deleted = append(this.deleted, request.URL.Path)
	case request.Method == http.MethodPost && this.onMessageSent != nil:
		this.onMessageSent()
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`{"id": "test-message"}`)),
		Request:    request,
	}, nil
}

func useFakeDiscord(t *testing.T) *fakeDiscord {
	t.Helper()
	// Run in a temporary directory, so we can't touch the real databases.
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}

	fake := &fakeDiscord{}
	oldHandle := session.Handle
	t.Cleanup(func() { session.Handle = oldHandle })
	var err error
	session.Handle, err = discordgo.New("")
	if err != nil {
		t.Fatal(err)
	}
	session.Handle.Client = &http.Client{Transport: fake}
	return fake
}

// Make every use of the test server's database fail.
func breakServerDb(t *testing.T) {
	t.Helper()
	if err := os.WriteFile("db/"+testServerId+".db", make([]byte, 65536), 0600); err != nil {
		t.Fatal(err)
	}
}

func newInteraction(data discordgo.InteractionData, kind discordgo.InteractionType) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		ID:        "test-interaction",
		Token:     "test-token",
		Type:      kind,
		Data:      data,
		GuildID:   testServerId,
		ChannelID: testChannelId,
		Member:    &discordgo.Member{User: &discordgo.User{ID: testUserId}},
	}}
}

func submitPrediction() {
	components := []discordgo.MessageComponent{}
	for _, value := range []string{"Question?", "Yes\nNo", "1 day", "2 days"} {
		components = append(components, &discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{&discordgo.TextInput{Value: value}},
		})
	}
	PredicationCreateSubmitHandler(session.Handle, newInteraction(
		discordgo.ModalSubmitInteractionData{Components: components}, discordgo.InteractionModalSubmit))
}

func expectResponse(t *testing.T, fake *fakeDiscord, want string) {
	t.Helper()
	if len(fake.responses) != 1 || !strings.Contains(fake.responses[0], want) {
		t.Errorf("Responses = %q, want one containing %q", fake.responses, want)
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
	fake := useFakeDiscord(t)
	if _, err := db.SetUserTimezone(testServerId, testUserId, "UTC"); err != nil {
		t.Fatal(err)
	}

	submitPrediction()

	expectResponse(t, fake, "Success!")
	expectEventCount(t, 2)
	prediction, err := db.GetPrediction(testServerId, 1)
	if err != nil {
		t.Fatal(err)
	}
	if prediction.MessageId != "test-message" {
		t.Errorf("MessageId = %q, want %q", prediction.MessageId, "test-message")
	}
}

func TestCreatePredictionUndoesEverythingWhenStoringFails(t *testing.T) {
	fake := useFakeDiscord(t)
	if _, err := db.SetUserTimezone(testServerId, testUserId, "UTC"); err != nil {
		t.Fatal(err)
	}
	// The prediction is stored right after its message is sent.
	fake.onMessageSent = func() { breakServerDb(t) }

	submitPrediction()

	expectResponse(t, fake, "Couldn't store prediction")
	expectEventCount(t, 0)
	if len(fake.deleted) != 1 || !strings.HasSuffix(fake.deleted[0], "/messages/test-message") {
		t.Errorf("Deleted = %q, want only the prediction's message", fake.deleted)
	}
}

func TestCreatePredictionRespondsWhenUserLookupFails(t *testing.T) {
	t.Run("command", func(t *testing.T) {
		fake := useFakeDiscord(t)
		breakServerDb(t)
		slashCommands.CreatePrediction.Handler(session.Handle, newInteraction(
			discordgo.ApplicationCommandInteractionData{Name: "create-prediction"},
			discordgo.InteractionApplicationCommand))
		expectResponse(t, fake, "Couldn't fetch user")
	})
	t.Run("modal", func(t *testing.T) {
		fake := useFakeDiscord(t)
		breakServerDb(t)
		submitPrediction()
		expectResponse(t, fake, "Couldn't fetch user")
	})
}
