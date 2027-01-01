package tama

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

const buyTamaEggCommandName string = "BuyTamaEgg"
const buyTamaEggConfirmPurchaseId string = buyTamaEggCommandName + ":ConfirmPurchase"
const buyTamaEggCancelPurchaseId string = buyTamaEggCommandName + ":CancelPurchase"

var BuyTamaEgg = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "buy-tama-egg",
		Description: "Buy a Tama egg. Cost increases the more you buy; you'll be asked to confirm purchase cost.",
	},
	Buttons: map[string]discordutil.InteractionHandler{
		buyTamaEggConfirmPurchaseId: handleBuyTamaEggConfirmPurchase,
		buyTamaEggCancelPurchaseId:  handleBuyTamaEggCancelPurchase,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		const cost float64 = constants.TamaEggPurchaseCost
		user, err := getPlayer(interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
			return
		}

		message := fmt.Sprintf("The cost to buy an egg is %s point%s.\nYou currently have %s point%s, ",
			utils.FormatUIFloat(cost), utils.Plural(cost), utils.FormatUIFloat(user.Points), utils.Plural(user.Points))
		if user.Points < cost {
			discordutil.ReplyPrivately(session, interaction, message+"**which isn't enough**.")
			return
		}
		discordutil.ReplyPrivately(session, interaction, message+"which is enough. Confirm purchase?",
			discordutil.ButtonRow(
				discordgo.Button{
					Label:    "Confirm",
					Style:    discordgo.PrimaryButton,
					CustomID: buyTamaEggConfirmPurchaseId,
				},
				discordgo.Button{
					Label:    "Cancel",
					Style:    discordgo.DangerButton,
					CustomID: buyTamaEggCancelPurchaseId,
				},
			))
	},
}

func handleBuyTamaEggConfirmPurchase(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	serverId := interaction.GuildID
	userId := interaction.Member.User.ID
	tama, user, err := tamas.BuyTamaEggWorkflow(serverId, interaction.ChannelID, userId)

	var channelMessage string
	var responseMessage string
	if err == nil {
		channelMessage += fmt.Sprintf("# <@%s> has bought a Tama egg! :moneybag::arrow_right::egg:\n"+
			"- Egg ID is #%d.\n"+
			"- Purchased for %s point%s *(%s remaining)*",
			userId, tama.Id, utils.FormatUIFloat(constants.TamaEggPurchaseCost),
			utils.Plural(constants.TamaEggPurchaseCost), utils.FormatUIFloat(user.Points))

		responseMessage += fmt.Sprintf("**Success!** You now have %s point%s.\n",
			utils.FormatUIFloat(user.Points), utils.Plural(user.Points))
		responseMessage += fmt.Sprintf("- Make sure to take care of it using `/care-tama %d`.\n", tama.Id)
		responseMessage += fmt.Sprintf("- You can check on the status of your egg with `/check-tama %d`.", tama.Id)
		// Add the user to the minigame role for later ease of @-ing them.
		err = tamas.AddUserToMinigameRole(session, serverId, userId)
		if err != nil {
			// Don't fail the whole command if this fails, just print it.
			log.Printf("Failed to add user %s to server %s's Tama minigame role: %s\n", userId, serverId, err.Error())
		}
	} else {
		responseMessage = fmt.Sprintf("Couldn't complete egg purchase: %s", err.Error())
	}

	discordutil.ReplaceMessage(session, interaction, responseMessage)
	if channelMessage != "" {
		_, err = session.ChannelMessageSend(interaction.ChannelID, channelMessage)
		if err != nil {
			log.Println("Couldn't send channel message:", err)
		}
	}

	log.Println("Tama egg purchase completed.")
}

func handleBuyTamaEggCancelPurchase(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if discordutil.ReplaceMessage(session, interaction, "Cancelled.") == nil {
		log.Println("Tama egg purchase cancelled.")
	}
}
