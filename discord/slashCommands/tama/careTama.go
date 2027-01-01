package tama

import (
	"errors"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
	"github.com/janimationd/JacuzziBot/workflows/tamas"
)

// Care for a Tama/egg
var CareTama = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "care-tama",
		Description: "Care for a Tama. Eggs get closer to hatching (24hr cooldown); Tamas get happier (8hr cooldown).",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "id",
				Description: "The ID of the Tama you want to care for.",
				Required:    true,
			},
		},
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, everyoneCanSee, err := careForTama(interaction)
		if err != nil {
			discordutil.ReplyPrivately(session, interaction, err.Error())
		} else if everyoneCanSee {
			discordutil.Reply(session, interaction, message)
		} else {
			discordutil.ReplyPrivately(session, interaction, message)
		}
	},
}

// Returns the message to reply with, and whether everyone should see it.
func careForTama(interaction *discordgo.InteractionCreate) (string, bool, error) {
	user, err := getPlayer(interaction)
	if err != nil {
		return "", false, err
	}
	id, err := getTamaId(interaction)
	if err != nil {
		return "", false, err
	}
	if _, err = getOwnedTama(interaction, id, "care for"); err != nil {
		return "", false, err
	}
	timezone, err := loadTimezone(user)
	if err != nil {
		return "", false, err
	}

	tama, modifyMoodResult, hatched, err := db.CareForTama(interaction.GuildID, id, timezone)
	if err != nil {
		return "", false, err
	}
	if modifyMoodResult.WasDead {
		return "", false, errors.New("Cannot care for a dead Tama.")
	}

	if hatched {
		message := fmt.Sprintf("# Tama #%d has hatched! :tada::hatching_chick::heart:\n"+
			"- <@%s> can now name it with `/name-tama %d`.\n"+
			"## Tama details\n",
			id, interaction.Member.User.ID, id)
		return message + tamas.GetTamaStatus(tama, timezone, ""), true, nil
	}

	nextTime := fmt.Sprintf("- You'll be able to care for it again at `%s` (in %s).",
		utils.FormatUITime(tama.GetNextCareTime().In(timezone)),
		utils.FormatUIDuration(time.Until(tama.GetNextCareTime())))
	if tama.IsEgg() {
		return fmt.Sprintf("You have cared for egg #%d!\n%s\n"+
			"- You need to care for it %d more times before it hatches!",
			id, nextTime, constants.EggCareHatchThreshold-tama.EggCareCount), false, nil
	}

	moodInfo := fmt.Sprintf("Its mood is already at maximum (%s).", tama.GetMoodString())
	if modifyMoodResult.FinalDelta > 0 {
		moodInfo = fmt.Sprintf("You've improved its mood, and it's now %s.", tama.GetMoodString())
	}
	return fmt.Sprintf("You have played with Tama %s!\n- %s\n%s", tama.GetNameAndId(), moodInfo, nextTime), false, nil
}
