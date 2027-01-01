package tama

import (
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
)

const ownerId, otherId, badTimezoneId, noTimezoneId = "owner", "other", "bad-timezone", "no-timezone"
const ownerTamaId, eggId, otherTamaId, badTimezoneTamaId = 1, 2, 3, 4

func setup(t *testing.T) *discordtest.FakeDiscord {
	t.Helper()
	fake := discordtest.New(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.RegisterTamaChannel(discordtest.ServerId, discordtest.ChannelId))
	for userId, timezone := range map[string]string{ownerId: "UTC", otherId: "UTC", badTimezoneId: "America/Nope"} {
		_, err := db.SetUserTimezone(discordtest.ServerId, userId, timezone)
		must(err)
	}
	for id, owner := range map[models.JacuzziId]string{
		ownerTamaId: ownerId, eggId: ownerId, otherTamaId: otherId, badTimezoneTamaId: badTimezoneId,
	} {
		tama := &models.Tama{
			Id:             id,
			Owner:          owner,
			LastFeedTime:   time.Now().Unix(),
			Relationships:  map[models.JacuzziId]models.RelationshipScore{},
			PositiveTraits: utils.NewSet[models.PositiveTrait](),
			NegativeTraits: utils.NewSet[models.NegativeTrait](),
			Parents:        utils.NewSet[models.JacuzziId](),
			Children:       utils.NewSet[models.JacuzziId](),
		}
		if id != eggId {
			tama.HatchedTime = time.Now().Unix()
			tama.EggCareCount = constants.EggCareHatchThreshold
		}
		must(db.StoreTama(discordtest.ServerId, discordtest.ChannelId, tama))
	}
	return fake
}

func expectReply(t *testing.T, fake *discordtest.FakeDiscord, want string, wantPrivate bool) {
	t.Helper()
	responses := fake.Responses(t)
	if len(responses) != 1 || !strings.Contains(responses[0].Content, want) {
		t.Fatalf("Responses = %v, want one containing %q", responses, want)
	}
	if private := responses[0].Flags == discordgo.MessageFlagsEphemeral; private != wantPrivate {
		t.Errorf("Private = %t, want %t", private, wantPrivate)
	}
}

func TestTamaCommandChecks(t *testing.T) {
	name := discordtest.StringOption("new-name", "Testy")
	for _, test := range []struct {
		name    string
		command *discordutil.SlashCommand
		userId  string
		tamaId  int
		options []discordtest.Option
		want    string
	}{
		{"no timezone", &BuyTamaEgg, noTimezoneId, 1, nil, "You must run `/set-timezone`"},
		{"invalid ID", &CareTama, ownerId, 0, nil, "Tama IDs must be greater than 0."},
		{"care for someone else's", &CareTama, ownerId, otherTamaId, nil, "You can only care for Tamas that you own."},
		{"feed someone else's", &FeedTama, ownerId, otherTamaId, nil, "You can only feed Tamas that you own."},
		{"name someone else's", &NameTama, ownerId, otherTamaId, []discordtest.Option{name},
			"You can only name Tamas that you own."},
		{"sell someone else's", &SellTama, ownerId, otherTamaId, nil, "You can only sell Tamas you own!"},
		{"transfer someone else's", &TransferTama, ownerId, otherTamaId,
			[]discordtest.Option{discordtest.UserOption("new-owner", badTimezoneId)},
			"You can only transfer Tamas that you own."},
		{"feed an egg", &FeedTama, ownerId, eggId, nil, "This Tama is still an egg."},
		{"name an egg", &NameTama, ownerId, eggId, []discordtest.Option{name}, "You cannot name Tamas before they hatch."},
		{"sell an egg", &SellTama, ownerId, eggId, nil, "You can't sell a Tama before it hatches!"},
		{"feed a full Tama", &FeedTama, ownerId, ownerTamaId, nil, "This Tama is already full."},
		// This used to crash the bot.
		{"feed with an invalid timezone", &FeedTama, badTimezoneId, badTimezoneTamaId, nil,
			"User's timezone America/Nope is invalid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := setup(t)
			options := append([]discordtest.Option{discordtest.IntOption("id", test.tamaId)}, test.options...)
			test.command.Handler(fake.Session, discordtest.Command(test.userId, options...))
			expectReply(t, fake, test.want, true)
		})
	}
}

func TestTamaCommandsRequireTheTamaChannel(t *testing.T) {
	commands := map[*discordutil.SlashCommand][]discordtest.Option{
		&BuyTamaEgg:           nil,
		&CareTama:             nil,
		&CheckTama:            nil,
		&ClaimTamaEgg:         nil,
		&FeedTama:             nil,
		&SellTama:             nil,
		&NameTama:             {discordtest.StringOption("new-name", "Testy")},
		&TransferTama:         {discordtest.UserOption("new-owner", otherId)},
		&ListTamaPlaytimes:    nil,
		&ScheduleTamaPlaytime: {discordtest.IntOption("hour", 1), discordtest.IntOption("minute", 2)},
		&CancelTamaPlaytime:   {discordtest.StringOption("id", "some-event")},
	}
	for command, options := range commands {
		t.Run(command.Command.Name, func(t *testing.T) {
			fake := setup(t)
			if command != &CancelTamaPlaytime {
				options = append(options, discordtest.IntOption("id", ownerTamaId))
			}
			interaction := discordtest.Command(ownerId, options...)
			interaction.ChannelID = "another-channel"
			command.Handler(fake.Session, interaction)
			expectReply(t, fake, "You must run this command in the <#"+discordtest.ChannelId+"> channel.", true)
		})
	}
}

func TestNameTamaIsAnnounced(t *testing.T) {
	fake := setup(t)
	for _, want := range []string{"has just named Tama #1 \"First\"!", "has just renamed Tama #1 \"Second\"!"} {
		fake.Requests = nil
		newName := strings.Split(want, "\"")[1]
		NameTama.Handler(fake.Session, discordtest.Command(ownerId,
			discordtest.IntOption("id", ownerTamaId), discordtest.StringOption("new-name", newName)))
		expectReply(t, fake, want, false)
	}
}

// Replacing a message mustn't make a private one public.
func TestCancelSaleStaysPrivate(t *testing.T) {
	fake := setup(t)
	click := discordtest.Button(ownerId, SellTamaCancelSaleId)
	click.Message.Flags = discordgo.MessageFlagsEphemeral
	HandleSellTamaCancelSale(fake.Session, click)
	expectReply(t, fake, "Cancelled.", true)
}
