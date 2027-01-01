package tama

import (
	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
)

// Print the help string for the Tama minigame
var TamaHelp = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "tama-help",
		Description: "Display supported features and commands for the Tama minigame.",
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		// Respond with feedback message
		discordutil.ReplyPrivately(session, interaction, utils.TamaHelp())
	},
}
