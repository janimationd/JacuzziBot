package tama

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// DANGEROUS!!! Wipe the Tamas minigame state back to nothing.
var WipeTamas = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "wipe-tamas",
		Description: "DANGEROUS!!! Wipe the Tamas minigame state back to nothing.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "confirm",
				Description: "You must type CONFIRM here.",
				Required:    true,
			},
		},
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		if !isConfirmed(interaction) {
			discordutil.ReplyPrivately(session, interaction, notConfirmedMessage)
			return
		}
		if err := db.WipeTamaBuckets(interaction.GuildID); err != nil {
			discordutil.ReplyPrivately(session, interaction,
				fmt.Sprintf("Couldn't wipe Tamas minigame: %s", err.Error()))
			return
		}
		discordutil.Reply(session, interaction, fmt.Sprintf("Tamas minigame state was completely wiped by <@%s>!",
			interaction.Member.User.ID))
	},
}
