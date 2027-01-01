package tama

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

// Check the status of a Tama
var CheckTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "check-tama",
		Description: "Check the status of a Tama (or all your Tamas).",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama you want to check. Omit to check all your Tamas.",
				Required:    false,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := checkTamas(interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func checkTamas(interaction *discordgo.InteractionCreate) (string, error) {
	user, err := getPlayer(interaction)
	if err != nil {
		return "", err
	}

	if discordutil.GetCommandOption(interaction, "id") != nil {
		id, err := getTamaId(interaction)
		if err != nil {
			return "", err
		}
		timezone, err := loadTimezone(user)
		if err != nil {
			return "", err
		}
		tama, err := db.GetTama(interaction.GuildID, id)
		if err != nil {
			return "", err
		}
		return truncateMessage(tamas.GetTamaStatus(tama, timezone, "#")), nil
	}

	ownedTamas, err := db.GetAllTamas(interaction.GuildID, interaction.Member.User.ID, false, false)
	if err != nil {
		return "", fmt.Errorf("Couldn't fetch all your owned Tamas: %w", err)
	}
	if len(ownedTamas) == 0 {
		return "", errors.New("You don't own any Tamas.")
	}
	timezone, err := loadTimezone(user)
	if err != nil {
		return "", err
	}

	message := "# All Tamas you own:\n"
	for _, id := range slices.Sorted(maps.Keys(ownedTamas)) {
		if ownedTamas[id].IsAlive() { // Skip any dead Tamas
			message += tamas.GetTamaStatus(ownedTamas[id], timezone, "##")
		}
	}
	return truncateMessage(message), nil
}

// Handle truncation of extremely long tama status lists.
func truncateMessage(message string) string {
	if utf8.RuneCountInString(message) <= discordutil.DiscordMessageRuneLimit {
		return message
	}
	const appendix = "[truncated]"
	return discordutil.SplitMessage(message, discordutil.DiscordMessageRuneLimit-len(appendix))[0] + appendix
}
