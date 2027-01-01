package tama

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// Schedule a UTC time each day during which the Tamas will play with each other.
var ListTamaPlaytimes = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:                     "list-tama-playtimes",
		Description:              "List all recurring Tama playtimes.",
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := listTamaPlaytimes(interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func listTamaPlaytimes(interaction *discordgo.InteractionCreate) (string, error) {
	if err := checkAdminChannel(interaction); err != nil {
		return "", err
	}

	playtimes, err := db.GetAllEvents("TamaPlaytime-" + interaction.GuildID)
	if err != nil {
		return "", fmt.Errorf("Failed to fetch all playtime events from the DB: %w", err)
	}
	if len(playtimes) == 0 {
		return "No Tama playtime events are scheduled.", nil
	}

	message := "All Tama playtime event IDs:"
	for _, event := range playtimes {
		message += fmt.Sprintf("\n- `%s`", event.ID)
	}
	return message, nil
}
