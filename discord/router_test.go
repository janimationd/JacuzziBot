package discord

import (
	"maps"
	"slices"
	"testing"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordtest"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/discord/handlers"
)

func newTestRouter() *router {
	return newRouter(commands, handlers.PredictionButtons, handlers.PredictionModals, handlers.DirectMessageButtons)
}

// Messages that were already sent keep their custom IDs, so changing one of these would break their buttons.
func TestCustomIdsStayTheSame(t *testing.T) {
	router := newTestRouter()
	wantButtons := []string{
		"BuyTamaEgg:CancelPurchase",
		"BuyTamaEgg:ConfirmPurchase",
		"DowngradeFlair:Cancel",
		"DowngradeFlair:Confirm",
		"PredictionBetButton",
		"PredictionCancelButton",
		"PredictionResolveButton",
		"SellTama:N",
		"SellTama:Y",
		"TransferTama:AcceptTransfer",
		"TransferTama:CancelTransfer",
		"UpgradeFlair:Cancel",
		"UpgradeFlair:Confirm",
	}
	if got := slices.Sorted(maps.Keys(router.buttons)); !slices.Equal(got, wantButtons) {
		t.Errorf("Buttons = %q, want %q", got, wantButtons)
	}
	wantModals := []string{
		"PredictionCancelModal",
		"PredictionCreateModal",
		"PredictionPlaceBetModal",
		"PredictionRaiseBetModal",
		"PredictionResolveModal",
	}
	if got := slices.Sorted(maps.Keys(router.modals)); !slices.Equal(got, wantModals) {
		t.Errorf("Modals = %q, want %q", got, wantModals)
	}
	wantDirectMessageButtons := []string{"EventReminder:OptIn", "EventReminder:OptOut"}
	if got := slices.Sorted(maps.Keys(router.directMessageButtons)); !slices.Equal(got, wantDirectMessageButtons) {
		t.Errorf("Direct message buttons = %q, want %q", got, wantDirectMessageButtons)
	}
}

func TestRouterMatchesInteractions(t *testing.T) {
	called := ""
	handler := func(name string) discordutil.InteractionHandler {
		return func(_ *discordgo.Session, _ *discordgo.InteractionCreate) { called = name }
	}
	router := newRouter(
		[]*discordutil.SlashCommand{
			{
				Command:      &discordgo.ApplicationCommand{Name: "test"},
				Handler:      handler("command"),
				Autocomplete: handler("autocomplete"),
				Buttons:      map[string]discordutil.InteractionHandler{"Test:Yes": handler("yes")},
			},
			{Command: &discordgo.ApplicationCommand{Name: "plain"}, Handler: handler("plain")},
		},
		map[string]discordutil.InteractionHandler{"Other": handler("other")},
		map[string]discordutil.InteractionHandler{"Form": handler("form")},
		map[string]discordutil.InteractionHandler{"Dm": handler("dm")},
	)
	command := func(name string, kind discordgo.InteractionType) *discordgo.InteractionCreate {
		return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
			Type:    kind,
			GuildID: discordtest.ServerId,
			Data:    discordgo.ApplicationCommandInteractionData{Name: name},
		}}
	}

	for _, test := range []struct {
		name        string
		interaction *discordgo.InteractionCreate
		want        string
	}{
		{"command", command("test", discordgo.InteractionApplicationCommand), "command"},
		{"unknown command", command("nope", discordgo.InteractionApplicationCommand), ""},
		{"autocomplete", command("test", discordgo.InteractionApplicationCommandAutocomplete), "autocomplete"},
		{"no autocomplete", command("plain", discordgo.InteractionApplicationCommandAutocomplete), ""},
		{"button", discordtest.Button("user", "Test:Yes"), "yes"},
		{"button with arguments", discordtest.Button("user", "Test:Yes|10|some text"), "yes"},
		{"button without a command", discordtest.Button("user", "Other|1"), "other"},
		{"only a prefix matches", discordtest.Button("user", "Test:YesMaybe"), ""},
		{"form", discordtest.Modal("user", "Form|3"), "form"},
		{"form isn't a button", discordtest.Button("user", "Form|3"), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			called = ""
			router.handle(nil, test.interaction)
			if called != test.want {
				t.Errorf("Called %q, want %q", called, test.want)
			}
		})
	}
}

func TestRouterRejectsDuplicateButtons(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Expected a panic")
		}
	}()
	none := func(_ *discordgo.Session, _ *discordgo.InteractionCreate) {}
	buttons := map[string]discordutil.InteractionHandler{"Same": none}
	newRouter([]*discordutil.SlashCommand{
		{Command: &discordgo.ApplicationCommand{Name: "test"}, Buttons: buttons},
	}, buttons, nil, nil)
}

// Nobody is a member of a direct message, so handlers that expect a server would crash.
func TestDirectMessages(t *testing.T) {
	fake := discordtest.New(t)
	called := ""
	router := newRouter(commands, handlers.PredictionButtons, handlers.PredictionModals,
		map[string]discordutil.InteractionHandler{
			"Dm": func(_ *discordgo.Session, _ *discordgo.InteractionCreate) { called = "dm" },
		})

	points := discordtest.Command("user")
	points.Data = discordgo.ApplicationCommandInteractionData{Name: "points"}
	for _, interaction := range []*discordgo.InteractionCreate{
		points,
		discordtest.Button("user", "PredictionBetButton|1"),
		discordtest.Modal("user", "PredictionCreateModal"),
	} {
		fake.Requests = nil
		router.handle(fake.Session, discordtest.InDirectMessage(interaction))
		responses := fake.Responses(t)
		if len(responses) != 1 || responses[0].Content != "Sorry, that only works in a server." {
			t.Errorf("Responses = %v, want one saying that it only works in a server", responses)
		}
	}

	router.handle(fake.Session, discordtest.InDirectMessage(discordtest.Button("user", "Dm|1")))
	if called != "dm" {
		t.Error("The direct message button's handler wasn't called")
	}
}
