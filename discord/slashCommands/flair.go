package slashCommands

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	"github.com/janimationd/JacuzziBot/workflows"
)

const upgradeFlairConfirmId = "UpgradeFlair:Confirm"
const upgradeFlairCancelId = "UpgradeFlair:Cancel"
const downgradeFlairConfirmId = "DowngradeFlair:Confirm"
const downgradeFlairCancelId = "DowngradeFlair:Cancel"

// Upgrade the user's flair level using points.
var UpgradeFlair = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "upgrade-flair",
		Description: "Upgrade your cosmetic flair level, changing the color of your name in the server sidebar.",
	},
	Buttons: map[string]discordutil.InteractionHandler{
		upgradeFlairConfirmId: handleUpgradeFlairConfirm,
		upgradeFlairCancelId:  handleUpgradeFlairCancel,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		promptFlairChange(session, interaction, "Next", upgradeFlairConfirmId, upgradeFlairCancelId,
			func(user models.User) (models.FlairLevel, string, error) {
				flair := models.FlairProps[user.Flair]
				if user.Flair == models.FlairMax-1 {
					return user.Flair, "", fmt.Errorf("You are already at maximum flair level: %s", flair.Name)
				}
				cost := models.FlairProps[user.Flair+1].TotalPointCost - flair.TotalPointCost
				if cost > user.Points {
					return user.Flair, "", fmt.Errorf(
						"You need %s point%s to upgrade your flair, but you only have %s!",
						utils.FormatUIFloat(cost), utils.Plural(cost), utils.FormatUIFloat(user.Points))
				}
				return user.Flair + 1, fmt.Sprintf("Upgrading will cost you **%s point%s**.\n\nConfirm upgrade?",
					utils.FormatUIFloat(cost), utils.Plural(cost)), nil
			})
	},
}

// Downgrade the user's flair level, returning points.
var DowngradeFlair = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "downgrade-flair",
		Description: "Downgrade your cosmetic flair level, getting back the points you used to purchase it.",
	},
	Buttons: map[string]discordutil.InteractionHandler{
		downgradeFlairConfirmId: handleDowngradeFlairConfirm,
		downgradeFlairCancelId:  handleDowngradeFlairCancel,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		promptFlairChange(session, interaction, "Previous", downgradeFlairConfirmId, downgradeFlairCancelId,
			func(user models.User) (models.FlairLevel, string, error) {
				if user.Flair == models.FlairNone {
					return user.Flair, "", errors.New("You don't have any flair to downgrade")
				}
				refund := models.FlairProps[user.Flair].TotalPointCost - models.FlairProps[user.Flair-1].TotalPointCost
				return user.Flair - 1, fmt.Sprintf(
					"Downgrading will return **%s point%s** to you.\n\nConfirm downgrade?",
					utils.FormatUIFloat(refund), utils.Plural(refund)), nil
			})
	},
}

// Ask the user to confirm changing their flair level. getChange returns the level to change to and the question to ask,
// or an error if the user can't change it.
func promptFlairChange(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	targetLabel string,
	confirmId string,
	cancelId string,
	getChange func(user models.User) (models.FlairLevel, string, error),
) {
	user, err := db.GetUser(interaction.GuildID, interaction.Member.User.ID)
	if err != nil {
		discordutil.ReplyPrivately(session, interaction,
			fmt.Sprintf("Couldn't load user details: %s\n", err.Error()))
		return
	}

	targetLevel, question, err := getChange(user)
	if err != nil {
		discordutil.ReplyPrivately(session, interaction, err.Error())
		return
	}

	current := models.FlairProps[user.Flair]
	target := models.FlairProps[targetLevel]
	message := fmt.Sprintf("- Your current flair level is **%s** (spent %s point%s so far, color = %s%s)\n",
		current.Name, utils.FormatUIFloat(current.TotalPointCost), utils.Plural(current.TotalPointCost),
		current.ColorName, current.ColorEmoji)
	message += fmt.Sprintf("- %s flair level is **%s** (%s total point cost, color = %s%s)\n\n",
		targetLabel, target.Name, utils.FormatUIFloat(target.TotalPointCost), target.ColorName, target.ColorEmoji)
	message += question

	discordutil.ReplyPrivately(session, interaction, message, discordutil.ButtonRow(
		discordgo.Button{
			Label: "Confirm",
			Style: discordgo.PrimaryButton,
			// Embed the target flair level into the button's custom ID
			CustomID: fmt.Sprintf("%s|%d", confirmId, targetLevel),
		},
		discordgo.Button{
			Label:    "Cancel",
			Style:    discordgo.DangerButton,
			CustomID: cancelId,
		},
	))
}

func handleUpgradeFlairConfirm(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	targetLevel := getTargetFlairLevel(interaction)
	confirmFlairChange(session, interaction, targetLevel-1, targetLevel, "upgrade",
		func(user models.User, pointsDiff float64) string {
			return fmt.Sprintf("This cost them **%s point%s** (for a total of %s spent on flair). They have %s left.",
				utils.FormatUIFloat(-pointsDiff), utils.Plural(-pointsDiff),
				utils.FormatUIFloat(models.FlairProps[targetLevel].TotalPointCost), utils.FormatUIFloat(user.Points))
		})
}

func handleDowngradeFlairConfirm(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	targetLevel := getTargetFlairLevel(interaction)
	confirmFlairChange(session, interaction, targetLevel+1, targetLevel, "downgrade",
		func(user models.User, pointsDiff float64) string {
			return fmt.Sprintf("This returned **%s point%s** to them (%s still spent on flair). They now have %s.",
				utils.FormatUIFloat(pointsDiff), utils.Plural(pointsDiff),
				utils.FormatUIFloat(models.FlairProps[targetLevel].TotalPointCost), utils.FormatUIFloat(user.Points))
		})
}

func getTargetFlairLevel(interaction *discordgo.InteractionCreate) models.FlairLevel {
	return models.FlairLevel(models.ParseCustomIdToInt(interaction.MessageComponentData().CustomID))
}

// Change the user's flair level and announce it. The verb is "upgrade" or "downgrade".
func confirmFlairChange(
	session *discordgo.Session,
	interaction *discordgo.InteractionCreate,
	currentLevel models.FlairLevel,
	targetLevel models.FlairLevel,
	verb string,
	describeCost func(user models.User, pointsDiff float64) string,
) {
	userId := interaction.Member.User.ID

	user, pointsDiff, err := changeFlair(session, interaction.GuildID, userId, currentLevel, targetLevel, verb)
	if err != nil {
		discordutil.ReplaceMessage(session, interaction, err.Error())
		return
	}
	discordutil.ReplaceMessage(session, interaction, "Done!")

	// Send channel message announcing the change with details
	flair := models.FlairProps[targetLevel]
	announcement := fmt.Sprintf("# <@%s> has just %sd their flair level! %s\n",
		userId, verb, strings.Repeat(":star:", int(targetLevel)))
	announcement += fmt.Sprintf("Now flair level %d: **%s** (%s%s)\n\n",
		targetLevel, flair.Name, flair.ColorName, flair.ColorEmoji)
	announcement += describeCost(user, pointsDiff) + "\n\n"
	announcement += "-# *Flair is a purely cosmetic role that changes the color of your name in the server sidebar. " +
		"You can modify your own using `/upgrade-flair` and `/downgrade-flair`.*"
	_, err = session.ChannelMessageSend(interaction.ChannelID, announcement)
	if err != nil {
		log.Printf("Couldn't send flair %s announcement: %s\n", verb, err.Error())
	}
}

// Change the user's flair level, points, and role. Returns the user and the change to their points.
func changeFlair(
	session *discordgo.Session,
	serverId string,
	userId string,
	currentLevel models.FlairLevel,
	targetLevel models.FlairLevel,
	verb string,
) (models.User, float64, error) {
	user, pointsDiff, err := db.ModifyUserFlairLevel(serverId, userId, currentLevel, targetLevel)
	if err != nil {
		return user, 0, fmt.Errorf("Couldn't modify user flair level: %w", err)
	}

	err = workflows.EnsureFlairRoles(session, serverId)
	if err != nil {
		err = fmt.Errorf("Couldn't ensure flair roles existed: %w", err)
	} else if err = workflows.ChangeUserFlairRole(session, serverId, userId, targetLevel); err != nil {
		err = fmt.Errorf("Couldn't update user's flair role: %w", err)
	}

	// Give back (or take back) the points if their role couldn't be changed
	if err != nil {
		_, _, rollbackErr := db.ModifyUserFlairLevel(serverId, userId, targetLevel, currentLevel)
		if rollbackErr != nil {
			err = fmt.Errorf("%w Also failed to rollback the flair %s: %w", err, verb, rollbackErr)
		}
		return user, 0, err
	}
	return user, pointsDiff, nil
}

func handleUpgradeFlairCancel(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if discordutil.ReplaceMessage(session, interaction, "Cancelled.") == nil {
		log.Println("Flair upgrade cancelled.")
	}
}

func handleDowngradeFlairCancel(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if discordutil.ReplaceMessage(session, interaction, "Cancelled.") == nil {
		log.Println("Flair downgrade cancelled.")
	}
}
