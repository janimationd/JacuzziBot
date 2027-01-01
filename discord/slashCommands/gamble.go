package slashCommands

import (
	"fmt"
	"math/rand"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
)

// Users can gamble their points away.
var Gamble = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "gamble",
		Description: "Wager some of your points, gambling to maybe earn more!",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "chance",
				Description: "What is the chance of winning? (e.g. \"3\" for 1 in 3 chance to make back triple your wager)",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionNumber,
				Name:        "wager",
				Description: "How many points are you wagering?",
				Required:    true,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		userId := interaction.Member.User.ID

		// Extract options/parameters
		chance := discordutil.GetCommandOption(interaction, "chance").IntValue()
		wager := discordutil.GetCommandOption(interaction, "wager").FloatValue()

		// Validations

		// Amount is invalid
		if wager <= 0 {
			discordutil.ReplyPrivately(session, interaction, "Your wager must be more than 0.")
			return
		}

		// User chose an invalid chance. Chance of 1 in 1 doesn't make sense, so must be at least 2.
		if chance < 2 {
			discordutil.ReplyPrivately(session, interaction, "Chance must be at least 2.")
			return
		}

		// Determine win or loss. They have a 1 in N chance to actually win.
		win := rand.Intn(int(chance)) == 0
		var winnings float64
		if win {
			winnings = wager * float64(chance)
		}

		user, err := db.GamblePoints(interaction.GuildID, userId, wager, winnings)
		if err != nil {
			// The error will have a user-facing message in the case where they don't have enough points.
			discordutil.ReplyPrivately(session, interaction, "Failed to gamble your points:\n\n"+err.Error())
			return
		}

		message := fmt.Sprintf("<@%s> wagered %s point%s with a 1 in %d chance of winning...",
			userId, utils.FormatUIFloat(wager), utils.Plural(wager), chance)

		if win {
			net := winnings - wager
			message += fmt.Sprintf("\n\n**And won %s point%s back** (+%s point%s net) :money_mouth:",
				utils.FormatUIFloat(winnings), utils.Plural(winnings), utils.FormatUIFloat(net), utils.Plural(net))
		} else {
			message += "\n\n**And lost the gamble** :frowning2:"
		}

		message += fmt.Sprintf(" They now have %s point%s.",
			utils.FormatUIFloat(user.Points), utils.Plural(user.Points))

		discordutil.Reply(session, interaction, message)
	},
}
