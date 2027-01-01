package tama

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// DANGEROUS!!! Restore the Tamas minigame from a previous file backup.
var RestoreTamas = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "restore-tamas",
		Description: "DANGEROUS!!! Restore the Tamas minigame from a previous file backup.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "timestamp",
				Description: "The time that the backup was made at.",
				Required:    true,
			}, {
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "confirm",
				Description: "You must type CONFIRM here.",
				Required:    true,
			},
		},
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		timestamp := discordutil.GetCommandOption(interaction, "timestamp").StringValue()

		if !isConfirmed(interaction) {
			discordutil.ReplyPrivately(session, interaction, notConfirmedMessage)
			return
		}
		if err := db.RestoreTamaBucketsFromBackup(interaction.GuildID, timestamp); err != nil {
			discordutil.ReplyPrivately(session, interaction,
				fmt.Sprintf("Couldn't restore Tamas minigame from backup: %s", err.Error()))
			return
		}
		discordutil.Reply(session, interaction, fmt.Sprintf("Tamas minigame restored from backup `%s` by <@%s>!",
			timestamp, interaction.Member.User.ID))
	},
}
