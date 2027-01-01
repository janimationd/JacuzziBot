package tama

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

var RegisterTamaChannel = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:                     "register-tama-channel",
		Description:              "Registers the current channel as a Tama minigame.",
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		err := db.RegisterTamaChannel(interaction.GuildID, interaction.ChannelID)

		var message string
		if err == nil {
			message = fmt.Sprintf("Successfully registered <#%s> as a Tama minigame channel.", interaction.ChannelID)
		} else {
			message = fmt.Sprintf("Failed to register <#%s> as a Tama minigame channel: %s",
				interaction.ChannelID, err.Error())
		}

		// Respond with feedback message
		discordutil.ReplyPrivately(session, interaction, message)
	},
}
