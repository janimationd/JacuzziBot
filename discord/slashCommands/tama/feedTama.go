package tama

import (
	"errors"
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
)

// Feed a Tama to reduce its hunger by 1.
var FeedTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name: "feed-tama",
		Description: fmt.Sprintf("Pay %s point%s to Feed a Tama, reducing its hunger by 1.",
			utils.FormatUIFloat(constants.TamaFeedCost), utils.Plural(constants.TamaFeedCost)),
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama to feed.",
				Required:    true,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := feedTama(interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func feedTama(interaction *discordgo.InteractionCreate) (string, error) {
	user, err := getPlayer(interaction)
	if err != nil {
		return "", err
	}
	id, err := getTamaId(interaction)
	if err != nil {
		return "", err
	}
	tama, err := getOwnedTama(interaction, id, "feed")
	if err != nil {
		return "", err
	}
	if tama.IsEgg() {
		return "", errors.New("This Tama is still an egg. You can only feed it after it hatches.")
	}
	timezone, err := loadTimezone(user)
	if err != nil {
		return "", err
	}
	if tama.Hunger(timezone) == 0 {
		return "", errors.New(
			"This Tama is already full. You don't need to feed it again until tomorrow (your local time).")
	}

	// Pay for the food and feed it.
	const cost = constants.TamaFeedCost
	tama, user, err = db.FeedTama(interaction.GuildID, id, interaction.Member.User.ID, cost, timezone)
	if err != nil {
		return "", err
	}

	message := fmt.Sprintf("You have fed %s one food, ", tama.GetNameAndId())
	newHunger := tama.Hunger(timezone)
	if newHunger > 0 {
		message += fmt.Sprintf("and it's still hungry! Feed it %d more time%s to satisfy its hunger.",
			newHunger, utils.Plural(newHunger))
	} else {
		message += "and now it's full!"
	}
	message += fmt.Sprintf("\n\nThe food cost %s point%s, so you now have %s point%s.",
		utils.FormatUIFloat(cost), utils.Plural(cost),
		utils.FormatUIFloat(user.Points), utils.Plural(user.Points))
	return message, nil
}
