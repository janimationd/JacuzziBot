package tama

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// Name a Tama
var NameTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "name-tama",
		Description: "Name a Tama. Tamas can only be named after hatching.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama you want to name.",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "new-name",
				Description: "The new name you want to give to the Tama.",
				Required:    true,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := nameTama(interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
			return
		}
		discordutil.Reply(session, interaction, message)
	},
}

func nameTama(interaction *discordgo.InteractionCreate) (string, error) {
	newName := discordutil.GetCommandOption(interaction, "new-name").StringValue()

	if _, err := getPlayer(interaction); err != nil {
		return "", err
	}
	id, err := getTamaId(interaction)
	if err != nil {
		return "", err
	}

	// Validate the name
	invalidName, err := regexp.MatchString(constants.InputDenylistRegex, newName)
	if err != nil {
		return "", fmt.Errorf("Couldn't validate new name string: %w", err)
	}
	if invalidName {
		return "", fmt.Errorf("Tama names must not contain any forbidden characters (``%s``) or newlines.",
			constants.InputDenylistForPrinting)
	}
	if length := utf8.RuneCountInString(newName); length > constants.MaxTamaNameLength {
		return "", fmt.Errorf("Tama names cannot exceed %d characters. Your name uses %d.",
			constants.MaxTamaNameLength, length)
	}

	tama, err := getOwnedTama(interaction, id, "name")
	if err != nil {
		return "", err
	}
	if _, err = strconv.ParseFloat(newName, 64); err == nil {
		return "", errors.New(
			"A Tama name cannot be purely a number, so we can easily distinguish it from an ID.")
	}
	if tama.IsEgg() {
		return "", errors.New("You cannot name Tamas before they hatch.")
	}

	if _, err = db.NameTama(interaction.GuildID, id, newName); err != nil {
		return "", err
	}

	// Change the final message if the Tama already had a name.
	verb := "named"
	if tama.Name != "" {
		verb = "renamed"
	}
	return fmt.Sprintf("<@%s> has just %s Tama #%d \"%s\"!", interaction.Member.User.ID, verb, id, newName), nil
}
