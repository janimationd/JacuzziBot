package tama

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// Cancel an existing scheduled playtime by ID.
var CancelTamaPlaytime = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "cancel-tama-playtime",
		Description: "Cancel an existing scheduled playtime by ID.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "id",
				Description: "The ID of the playtime event. You can see the IDs of all events with /list-tama-playtimes.",
				Required:    true,
			},
		},
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := cancelTamaPlaytime(interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func cancelTamaPlaytime(interaction *discordgo.InteractionCreate) (string, error) {
	eventId := discordutil.GetCommandOption(interaction, "id").StringValue()

	if err := checkAdminChannel(interaction); err != nil {
		return "", err
	}

	// Make sure the ID only applies to this server before trying to use it.
	matched, err := regexp.MatchString(fmt.Sprintf("TamaPlaytime-%s-.*", interaction.GuildID), eventId)
	if err != nil {
		return "", fmt.Errorf("Couldn't validate event ID: %w", err)
	}
	if !matched || !db.CancelEvent(eventId) {
		return "", errors.New("You must provide a valid ID for an existing playtime event this server.")
	}
	return "Tama Playtime event cancelled.", nil
}
