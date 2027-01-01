package tama

import (
	"errors"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

const transferTamaCommandName string = "TransferTama"
const transferTamaAcceptTransferId string = transferTamaCommandName + ":AcceptTransfer"
const transferTamaCancelTransferId string = transferTamaCommandName + ":CancelTransfer"

// Transfer a Tama to another person
var TransferTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "transfer-tama",
		Description: "Transfer a Tama to another person.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama you want to transfer.",
				Required:    true,
			},
			{
				Type: discordgo.ApplicationCommandOptionUser,
				Name: "new-owner",
				Description: "The person to transfer the Tama to. " +
					"They'll have to accept the transfer after you initiate it.",
				Required: true,
			},
		},
	},
	Buttons: map[string]discordutil.InteractionHandler{
		transferTamaAcceptTransferId: handleTransferTamaAcceptTransfer,
		transferTamaCancelTransferId: handleTransferTamaCancelTransfer,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		tamaId, message, err := startTamaTransfer(session, interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
			return
		}
		discordutil.Reply(session, interaction, message, discordutil.ButtonRow(
			discordgo.Button{
				Label:    "Accept",
				Style:    discordgo.PrimaryButton,
				CustomID: fmt.Sprintf("%s|%d", transferTamaAcceptTransferId, tamaId),
			},
			discordgo.Button{
				Label:    "Reject/Cancel",
				Style:    discordgo.DangerButton,
				CustomID: fmt.Sprintf("%s|%d", transferTamaCancelTransferId, tamaId),
			},
		))
	},
}

// Returns the Tama's ID, and the message asking the new owner to accept it.
func startTamaTransfer(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
) (models.JacuzziId, string, error) {
	serverId := interaction.GuildID
	userId := interaction.Member.User.ID
	newOwnerId := discordutil.GetCommandOption(interaction, "new-owner").UserValue(session).ID

	newOwner, err := getUser(serverId, newOwnerId)
	if err != nil {
		return models.NoId, "", err
	}
	tamaId, err := getTamaId(interaction)
	if err != nil {
		return models.NoId, "", err
	}
	if userId == newOwnerId {
		return models.NoId, "", errors.New("You can only transfer to someone else.")
	}
	if newOwnerId == session.State.User.ID {
		return models.NoId, "", errors.New("Thanks, but I'm not playing the game :smile:")
	}
	if err = checkPlayerChannel(interaction); err != nil {
		return models.NoId, "", err
	}
	if newOwner.Timezone == "" {
		return models.NoId, "", fmt.Errorf("<@%s> must run `/set-timezone` before receiving a Tama.", newOwnerId)
	}

	tama, err := db.GetTama(serverId, tamaId)
	if err != nil {
		return models.NoId, "", err
	}
	if tama.Owner != userId {
		return models.NoId, "", errors.New("You can only transfer Tamas that you own.")
	}

	if _, err = db.CreateTamaTransfer(serverId, tamaId, userId, newOwnerId); err != nil {
		return models.NoId, "", fmt.Errorf("Couldn't create Tama transfer: %w", err)
	}
	return tamaId, fmt.Sprintf("<@%s> wants to transfer Tama %s to <@%s>.",
		userId, tama.GetNameAndId(), newOwnerId), nil
}

func handleTransferTamaAcceptTransfer(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	tamaId := models.ParseCustomIdToJacuzziId(interaction.MessageComponentData().CustomID)

	tamaTransfer, err := tamas.TransferTamaWorkflow(
		interaction.GuildID, tamaId, interaction.Member.User.ID, session, interaction)
	if err != nil {
		log.Println(err)
		discordutil.ReplyPrivately(session, interaction, err.Error())
		return
	}
	finishTamaTransfer(session, interaction, fmt.Sprintf("Transfer of Tama #%d from <@%s> to <@%s> complete!",
		tamaId, tamaTransfer.OldOwnerId, tamaTransfer.NewOwnerId))
}

func handleTransferTamaCancelTransfer(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	tamaId := models.ParseCustomIdToJacuzziId(interaction.MessageComponentData().CustomID)

	if err := cancelTamaTransfer(interaction.GuildID, tamaId, interaction.Member.User.ID); err != nil {
		log.Println(err)
		discordutil.ReplyPrivately(session, interaction, err.Error())
		return
	}
	finishTamaTransfer(session, interaction, "Tama transfer cancelled.")
}

func cancelTamaTransfer(serverId string, tamaId models.JacuzziId, userId string) error {
	tamaTransfer, err := db.GetTamaTransfer(serverId, tamaId)
	if err != nil {
		return err
	}
	if tamaTransfer == nil {
		return fmt.Errorf("There is no pending transfer for Tama #%d.", tamaId)
	}
	if tamaTransfer.OldOwnerId != userId && tamaTransfer.NewOwnerId != userId {
		return errors.New("Only the people involved in the transfer can cancel it.")
	}
	return db.DeleteTamaTransfer(serverId, tamaId)
}

// Add the result to the original message, removing its buttons.
func finishTamaTransfer(session *discordgo.Session, interaction *discordgo.InteractionCreate, result string) {
	message := fmt.Sprintf("> %s\n%s", interaction.Message.Content, result)
	if discordutil.ReplaceMessage(session, interaction, message) == nil {
		log.Println(message)
	}
}
