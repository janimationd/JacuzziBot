package handlers

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/workflows"
)

// Handlers for buttons on direct messages, indexed by custom ID (without arguments). These don't have a server or a
// member in the interaction, only a user.
var DirectMessageButtons = map[string]discordutil.InteractionHandler{
	workflows.EventReminderOptOutButtonId: eventReminderButtonHandler(true),
	workflows.EventReminderOptInButtonId:  eventReminderButtonHandler(false),
}

func eventReminderButtonHandler(optOut bool) discordutil.InteractionHandler {
	return func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		_, serverId, _ := strings.Cut(interaction.MessageComponentData().CustomID, "|")
		if err := db.SetOptedOutOfEventReminders(serverId, interaction.User.ID, optOut); err != nil {
			discordutil.ReplyPrivately(session, interaction,
				fmt.Sprintf("Couldn't change your event reminders: %s", err.Error()))
			return
		}
		content, button := workflows.UpdateEventReminder(interaction.Message.Content, serverId, optOut)
		discordutil.ReplaceMessage(session, interaction, content, button)
	}
}
