package discordutil

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func respond(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	responseType discordgo.InteractionResponseType,
	data *discordgo.InteractionResponseData,
) error {
	err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: responseType,
		Data: data,
	})
	if err != nil {
		log.Printf("Couldn't respond to interaction: %s\n", err.Error())
	}
	return err
}

// Reply to a command, button, or form with a message that everyone can see. Any failure is already logged.
func Reply(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	message string,
	components ...discordgo.MessageComponent,
) error {
	return respond(session, interaction, discordgo.InteractionResponseChannelMessageWithSource,
		&discordgo.InteractionResponseData{
			Content:    message,
			Components: components,
		})
}

// Reply to a command, button, or form with a message that only the user can see. Any failure is already logged.
func ReplyPrivately(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	message string,
	components ...discordgo.MessageComponent,
) error {
	return respond(session, interaction, discordgo.InteractionResponseChannelMessageWithSource,
		&discordgo.InteractionResponseData{
			Content:    message,
			Flags:      discordgo.MessageFlagsEphemeral,
			Components: components,
		})
}

// Respond to a button by replacing the message that it's on, which also removes all of its buttons (unless new ones are
// given). Private messages stay private. Any failure is already logged.
func ReplaceMessage(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	message string,
	components ...discordgo.MessageComponent,
) error {
	return respond(session, interaction, discordgo.InteractionResponseUpdateMessage,
		&discordgo.InteractionResponseData{
			Content:    message,
			Flags:      interaction.Message.Flags & discordgo.MessageFlagsEphemeral,
			Components: append([]discordgo.MessageComponent{}, components...),
		})
}

// Put buttons next to each other, for use as a message component.
func ButtonRow(buttons ...discordgo.Button) discordgo.MessageComponent {
	row := discordgo.ActionsRow{}
	for _, button := range buttons {
		row.Components = append(row.Components, button)
	}
	return row
}
