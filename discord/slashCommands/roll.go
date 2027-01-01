package slashCommands

import (
	"fmt"
	"math/rand"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// Roll an X-sided die.
var Roll = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "roll",
		Description: "Roll X Y-sided dice.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "sides",
				Description: "How many sides does each die have?",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "count",
				Description: "How many dice are you rolling? Defaults to 1 if not provided.",
				Required:    false,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		// Extract options/parameters
		sides64 := discordutil.GetCommandOption(interaction, "sides").IntValue()
		countOpt := discordutil.GetCommandOption(interaction, "count")
		count := 1
		if countOpt != nil {
			count = int(countOpt.IntValue())
		}

		// Validations

		var sideLimit int64 = 1000
		countLimit := 10000

		if sides64 < 2 || sides64 > sideLimit {
			discordutil.ReplyPrivately(session, interaction,
				fmt.Sprintf("Sides must be between 2 and %d (inclusive).", sideLimit))
			return
		}
		if count < 1 || count > countLimit {
			discordutil.ReplyPrivately(session, interaction,
				fmt.Sprintf("Count must be between 1 and %d (inclusive).", countLimit))
			return
		}
		sides := int(sides64)

		// Make the roll(s)
		var message string
		if count == 1 {
			message = fmt.Sprintf("Rolling a %d-sided die...\n\n", sides)
		} else {
			message = fmt.Sprintf("Rolling %d %d-sided dice...\n\n", count, sides)
		}

		rolls := make([]int, count)
		for i := range count {
			rolls[i] = rand.Intn(sides) + 1
		}

		if count == 1 {
			message += fmt.Sprintf("**Rolled a `%d`!**", rolls[0])
		} else {
			message += "Rolled:\n```\n"
			total := 0
			displayLimit := 100
			for i := range count {
				total += rolls[i]
				// Only show the first 100 rolls so the message doesn't get too large.
				if i < displayLimit {
					if i < count-1 {
						message += fmt.Sprintf("%d + ", rolls[i])
					} else {
						message += fmt.Sprintf("%d\n", rolls[i])
					}
				}
			}
			if count > displayLimit {
				message += fmt.Sprintf("... [only showing first %d rolls]", displayLimit)
			}
			message += fmt.Sprintf("```\n**Total = `%d`!**", total)
		}

		discordutil.Reply(session, interaction, message)
	},
}
