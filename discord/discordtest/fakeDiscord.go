// Helpers for testing code that talks to Discord. Nothing is sent over the network.
package discordtest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/discord/session"
)

const ServerId, ChannelId, UserId, BotId = "test-server", "test-channel", "test-user", "test-bot"

// The ID given to every message that's sent
const MessageId = "test-message"

// A request that would have been sent to Discord
type Request struct {
	Method string
	Path   string
	Body   string
}

// Stands in for Discord, recording everything that's sent to it.
type FakeDiscord struct {
	Session *discordgo.Session
	// Every request that could change something, in order
	Requests []Request
	// Called when a channel message is sent
	OnMessageSent func()

	roles []*discordgo.Role
}

// Replace the Discord session with a fake one, and use empty databases in a temporary directory (so that tests can't
// touch the real ones).
func New(t *testing.T) *FakeDiscord {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}

	fake := &FakeDiscord{}
	var err error
	fake.Session, err = discordgo.New("")
	if err != nil {
		t.Fatal(err)
	}
	fake.Session.Client = &http.Client{Transport: fake}
	fake.Session.State.User = &discordgo.User{ID: BotId, Username: BotId}

	oldHandle := session.Handle
	t.Cleanup(func() { session.Handle = oldHandle })
	session.Handle = fake.Session
	return fake
}

// Implements http.RoundTripper.
func (this *FakeDiscord) RoundTrip(request *http.Request) (*http.Response, error) {
	body := ""
	if request.Body != nil {
		bytes, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		body = string(bytes)
	}

	path := request.URL.Path
	lastPart := path[strings.LastIndex(path, "/")+1:]
	if request.Method != http.MethodGet {
		this.Requests = append(this.Requests, Request{Method: request.Method, Path: path, Body: body})
	}

	var response any = struct{}{}
	switch {
	case strings.Contains(path, "/messages"):
		response = map[string]string{"id": MessageId}
		if request.Method == http.MethodPost && this.OnMessageSent != nil {
			this.OnMessageSent()
		}
	case strings.HasSuffix(path, "/roles") && request.Method == http.MethodPost:
		role := &discordgo.Role{}
		if err := json.Unmarshal([]byte(body), role); err != nil {
			return nil, err
		}
		role.ID = fmt.Sprintf("role-%d", len(this.roles)+1)
		this.roles = append(this.roles, role)
		response = role
	case strings.HasSuffix(path, "/roles"):
		response = this.roles
	case strings.Contains(path, "/members/"):
		response = map[string]any{"user": map[string]string{"id": lastPart, "username": lastPart}}
	case strings.Contains(path, "/users/"):
		response = map[string]string{"id": lastPart, "username": lastPart}
	case strings.Contains(path, "/guilds/"):
		response = map[string]any{"id": lastPart, "roles": this.roles}
	}

	responseBody, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(string(responseBody))),
		Request:    request,
	}, nil
}

// Get the responses to interactions, in order.
func (this *FakeDiscord) Responses(t *testing.T) []discordgo.InteractionResponseData {
	t.Helper()
	responses := []discordgo.InteractionResponseData{}
	for _, request := range this.Requests {
		if !strings.HasSuffix(request.Path, "/callback") {
			continue
		}
		var response struct {
			Data struct {
				Content string
				Flags   discordgo.MessageFlags
			}
		}
		if err := json.Unmarshal([]byte(request.Body), &response); err != nil {
			t.Fatal(err)
		}
		responses = append(responses, discordgo.InteractionResponseData{
			Content: response.Data.Content,
			Flags:   response.Data.Flags,
		})
	}
	return responses
}

// Get the paths of the requests with this method, in order.
func (this *FakeDiscord) Paths(method string) []string {
	paths := []string{}
	for _, request := range this.Requests {
		if request.Method == method {
			paths = append(paths, request.Path)
		}
	}
	return paths
}

// Make every use of the test server's database fail.
func BreakServerDb(t *testing.T) {
	t.Helper()
	if err := os.WriteFile("db/"+ServerId+".db", make([]byte, 65536), 0600); err != nil {
		t.Fatal(err)
	}
}

func newInteraction(
	userId string,
	kind discordgo.InteractionType,
	data discordgo.InteractionData,
) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		ID:        "test-interaction",
		Token:     "test-token",
		Type:      kind,
		Data:      data,
		GuildID:   ServerId,
		ChannelID: ChannelId,
		Message:   &discordgo.Message{ID: MessageId, Content: "Original message"},
		Member:    &discordgo.Member{User: &discordgo.User{ID: userId, Username: userId}},
	}}
}

type Option = *discordgo.ApplicationCommandInteractionDataOption

func IntOption(name string, value int) Option {
	// Discord's numbers are parsed from JSON as float64.
	return &discordgo.ApplicationCommandInteractionDataOption{
		Type: discordgo.ApplicationCommandOptionInteger, Name: name, Value: float64(value)}
}

func NumberOption(name string, value float64) Option {
	return &discordgo.ApplicationCommandInteractionDataOption{
		Type: discordgo.ApplicationCommandOptionNumber, Name: name, Value: value}
}

func StringOption(name string, value string) Option {
	return &discordgo.ApplicationCommandInteractionDataOption{
		Type: discordgo.ApplicationCommandOptionString, Name: name, Value: value}
}

func UserOption(name string, userId string) Option {
	return &discordgo.ApplicationCommandInteractionDataOption{
		Type: discordgo.ApplicationCommandOptionUser, Name: name, Value: userId}
}

// The user runs a slash command.
func Command(userId string, options ...Option) *discordgo.InteractionCreate {
	return newInteraction(userId, discordgo.InteractionApplicationCommand,
		discordgo.ApplicationCommandInteractionData{Options: options})
}

// The user clicks a button.
func Button(userId string, customId string) *discordgo.InteractionCreate {
	return newInteraction(userId, discordgo.InteractionMessageComponent,
		discordgo.MessageComponentInteractionData{CustomID: customId})
}

// The user submits a form with one value per text input.
func Modal(userId string, customId string, values ...string) *discordgo.InteractionCreate {
	data := discordgo.ModalSubmitInteractionData{CustomID: customId}
	for _, value := range values {
		data.Components = append(data.Components, &discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{&discordgo.TextInput{Value: value}},
		})
	}
	return newInteraction(userId, discordgo.InteractionModalSubmit, data)
}

// Move the interaction to a direct message with the bot, where there's a user instead of a server and its member.
func InDirectMessage(interaction *discordgo.InteractionCreate) *discordgo.InteractionCreate {
	interaction.GuildID = ""
	interaction.User = interaction.Member.User
	interaction.Member = nil
	return interaction
}
