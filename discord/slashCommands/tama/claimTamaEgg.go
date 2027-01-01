package tama

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

// Returns whether or not the user can claim the egg, along with a reason if not.
func canUserClaimEgg(serverId string, userId string, tama *models.Tama) (bool, string) {
	eggAge := time.Now().Unix() - tama.EggLaidTime
	// Only owners of the parent Tamas can claim within this window
	if eggAge < constants.OnlyParentOwnersCanClaimSeconds {
		for parentId := range tama.Parents.All() {
			parent, err := db.GetTama(serverId, parentId)
			if err != nil {
				log.Printf("Failed to fetch parent info for Tama %d: %s\n", parentId, err.Error())
				continue
			}
			if parent.Owner == userId {
				return true, ""
			}
		}
		hoursRemaining := float64(constants.OnlyParentOwnersCanClaimSeconds-eggAge) / 60 / 60
		return false, fmt.Sprintf("Cannot claim egg yet. "+
			"For the next %.2f hour%s only the owners of the egg's parent Tamas can claim it.",
			hoursRemaining,
			utils.Plural(hoursRemaining),
		)
	} else {
		return true, ""
	}
}

// Claim an unclaimed Tama egg
var ClaimTamaEgg = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "claim-tama-egg",
		Description: "Claim an unclaimed Tama egg.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the egg you want to claim.",
				Required:    true,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := claimTamaEgg(session, interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
			return
		}
		discordutil.Reply(session, interaction, message)
	},
}

func claimTamaEgg(session *discordgo.Session, interaction *discordgo.InteractionCreate) (string, error) {
	userId := interaction.Member.User.ID
	serverId := interaction.GuildID

	if _, err := getPlayer(interaction); err != nil {
		return "", err
	}
	id, err := getTamaId(interaction)
	if err != nil {
		return "", err
	}

	// Check if an unclaimed egg with that ID exists.
	tama, err := db.GetTama(serverId, id)
	if err != nil {
		return "", err
	}
	if canClaim, reason := canUserClaimEgg(serverId, userId, tama); !canClaim {
		return "", errors.New(reason)
	}

	if _, err = db.ChangeTamaOwner(serverId, id, userId, false); err != nil {
		return "", err
	}
	if err = tamas.AddUserToMinigameRole(session, serverId, userId); err != nil {
		// Don't fail the whole command if this fails, just print it.
		log.Printf("Failed to add user %s to server %s's Tama minigame role: %s\n", userId, serverId, err.Error())
	}
	return fmt.Sprintf("<@%s> has just claimed Tama egg #%d!", userId, id), nil
}
