package tama

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

const sellTamaCommandName string = "SellTama"
const sellTamaConfirmSaleId string = sellTamaCommandName + ":Y"
const sellTamaCancelSaleId string = sellTamaCommandName + ":N"

var SellTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "sell-tama",
		Description: "Sell a Tama, removing it from the game permanently. Value increases with age and mood.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama to sell.",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "flavor-text",
				Description: "Optional text describing how your Tama spends the rest of its life.",
				Required:    false,
			},
		},
	},
	Buttons: map[string]discordutil.InteractionHandler{
		sellTamaConfirmSaleId: handleSellTamaConfirmSale,
		sellTamaCancelSaleId:  handleSellTamaCancelSale,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, confirmId, err := getSellPrompt(interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
			return
		}
		discordutil.ReplyPrivately(session, interaction, message, discordutil.ButtonRow(
			discordgo.Button{
				Label:    "Confirm",
				Style:    discordgo.DangerButton,
				CustomID: confirmId,
			},
			discordgo.Button{
				Label:    "Cancel",
				Style:    discordgo.PrimaryButton,
				CustomID: sellTamaCancelSaleId,
			},
		))
	},
}

// Returns the message asking the user to confirm the sale, and the custom ID of the confirm button.
func getSellPrompt(interaction *discordgo.InteractionCreate) (string, string, error) {
	serverId := interaction.GuildID
	flavorText := ""
	if option := discordutil.GetCommandOption(interaction, "flavor-text"); option != nil {
		flavorText = option.StringValue()
		log.Printf("Flavor text: %s\n", flavorText)
	}

	if _, err := getPlayer(interaction); err != nil {
		return "", "", err
	}
	id, err := getTamaId(interaction)
	if err != nil {
		return "", "", err
	}

	// Validate the flavor text
	invalidText, err := regexp.MatchString(constants.InputDenylistRegex, flavorText)
	if err != nil {
		return "", "", fmt.Errorf("Couldn't validate flavor text: %w", err)
	}
	if invalidText {
		return "", "", fmt.Errorf("Flavor text must not contain any forbidden characters (``%s``) or newlines.",
			constants.InputDenylistForPrinting)
	}
	// Make sure the Discord API limit for CustomIds on the Confirm button is respected.
	prefix := fmt.Sprintf("%s|%d|", sellTamaConfirmSaleId, id)
	maxLength := constants.MaxCustomIdRuneLength - utf8.RuneCountInString(prefix)
	if utf8.RuneCountInString(flavorText) > maxLength {
		return "", "", fmt.Errorf("Flavor text must be %d characters or less.", maxLength)
	}

	tama, err := db.GetTama(serverId, id)
	if err != nil {
		return "", "", fmt.Errorf("Couldn't fetch Tama info: %w", err)
	}
	if tama.IsDead() {
		return "", "", errors.New("You can't sell a dead Tama!")
	}
	if tama.IsEgg() {
		return "", "", fmt.Errorf("You can't sell a Tama before it hatches! (`/care-tama %d` until it hatches)", id)
	}
	if tama.Owner != interaction.Member.User.ID {
		return "", "", errors.New("You can only sell Tamas you own!")
	}

	sellValue, equation := tama.SellValueAndEquation()
	message := fmt.Sprintf("Tama %s would sell for **%s point%s** right now.\n\n",
		tama.GetNameAndId(), utils.FormatUIFloat(sellValue), utils.Plural(sellValue))
	message += fmt.Sprintf("`%s`\n\n", equation)
	// Describe consequences for its love target if it has one
	if tama.LoveTarget != models.NoId {
		loveTarget, err := db.GetTama(serverId, tama.LoveTarget)
		if err != nil {
			log.Printf("Couldn't fetch tama love target %d's details: %s\n", tama.LoveTarget, err.Error())
		} else {
			newMood := max(loveTarget.Mood-constants.TamaSaleLoveTargetMoodDamage, -models.TamaMoodLimit+1)
			message += fmt.Sprintf("Since %s loves your Tama, **selling will break its heart**, "+
				"causing it to lose %d mood (stopping short of death). This will leave it at %s.\n\n",
				loveTarget.GetNameAndId(), constants.TamaSaleLoveTargetMoodDamage,
				models.PreviewMoodString(newMood, loveTarget.Id))
		}
	}
	message += "Your Tama will leave the game **PERMANENTLY**. Are you sure you want to sell it?"
	return message, prefix + flavorText, nil
}

func handleSellTamaConfirmSale(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	serverId := interaction.GuildID
	userId := interaction.Member.User.ID
	customId := interaction.MessageComponentData().CustomID
	tamaId, flavorText := models.ParseCustomIdToJacuzziIdAndString(customId)

	result, err := tamas.SellTamaWorkflow(serverId, userId, tamaId)
	var responseMessage string
	if err != nil {
		responseMessage = fmt.Sprintf("Couldn't sell Tama: %s", err.Error())
	}
	tama := result.DeletedTama
	user := result.Owner
	loveTarget := result.LoveTargetTama

	var channelMessage string
	if responseMessage == "" {
		sellValue, equation := tama.SellValueAndEquation()
		channelMessage = fmt.Sprintf("# <@%s> has sold Tama %s! :wave::face_holding_back_tears::moneybag:",
			userId, tama.GetNameAndId())
		channelMessage += fmt.Sprintf("\nSell value: **%s point%s**",
			utils.FormatUIFloat(sellValue), utils.Plural(sellValue))
		channelMessage += fmt.Sprintf("\n\n`%s`", equation)
		if flavorText != "" {
			channelMessage += fmt.Sprintf("\n\nProvided flavor text:\n> \"%s\"", flavorText)
		}
		if loveTarget != nil {
			channelMessage += fmt.Sprintf("\n\nTama %s (owned by <@%s>) was in love with this Tama, "+
				"**and its heart broke :broken_heart:**, taking %d mood damage (now at %s).",
				loveTarget.GetNameAndId(), loveTarget.Owner, constants.TamaSaleLoveTargetMoodDamage,
				loveTarget.GetMoodString())
		}

		responseMessage = fmt.Sprintf("**Success!** You now have %s point%s.\n",
			utils.FormatUIFloat(user.Points), utils.Plural(user.Points))
	}

	discordutil.ReplaceMessage(session, interaction, responseMessage)
	if channelMessage != "" {
		_, err = session.ChannelMessageSend(interaction.ChannelID, channelMessage)
		if err != nil {
			log.Println("Couldn't send channel message:", err)
		}
	}

	log.Println("Tama sale completed.")
}

func handleSellTamaCancelSale(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if discordutil.ReplaceMessage(session, interaction, "Cancelled.") == nil {
		log.Println("Tama sale cancelled.")
	}
}
