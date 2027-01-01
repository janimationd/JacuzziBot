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
)

// Checks that are shared by the Tama commands. The errors are all meant to be shown to the user.

// Only allow users with "Manage Guild/Server" permission to run admin commands.
var manageGuildPerms = int64(discordgo.PermissionManageGuild)

func checkChannel(interaction *discordgo.InteractionCreate, adviceIfNotRegistered string) error {
	registeredChannelId := db.GetTamaChannel(interaction.GuildID)
	if registeredChannelId == "" {
		return fmt.Errorf("No channel is registered as a Tama minigame yet (%s).", adviceIfNotRegistered)
	}
	if registeredChannelId != interaction.ChannelID {
		return fmt.Errorf("You must run this command in the <#%s> channel.", registeredChannelId)
	}
	return nil
}

// Make sure that a player's command is being run in the Tama channel.
func checkPlayerChannel(interaction *discordgo.InteractionCreate) error {
	return checkChannel(interaction, "talk to an admin")
}

// Make sure that an admin's command is being run in the Tama channel.
func checkAdminChannel(interaction *discordgo.InteractionCreate) error {
	return checkChannel(interaction, "run `/register-tama-channel` first")
}

func getUser(serverId string, userId string) (models.User, error) {
	user, err := db.GetUser(serverId, userId)
	if err != nil {
		log.Printf("Couldn't load user %s: %s\n", userId, err.Error())
		return user, errors.New("Couldn't load user details" + constants.ErrorReportMessageSuffix)
	}
	return user, nil
}

// Get the user running the command, making sure that they have a timezone and are in the Tama channel.
func getPlayer(interaction *discordgo.InteractionCreate) (models.User, error) {
	user, err := getUser(interaction.GuildID, interaction.Member.User.ID)
	if err != nil {
		return user, err
	}
	if user.Timezone == "" {
		return user, errors.New("You must run `/set-timezone` before running this command.")
	}
	return user, checkPlayerChannel(interaction)
}

func loadTimezone(user models.User) (*time.Location, error) {
	timezone, err := time.LoadLocation(user.Timezone)
	if err != nil {
		return nil, fmt.Errorf("User's timezone %s is invalid: %w", user.Timezone, err)
	}
	return timezone, nil
}

// Get the command's "id" option, which must have been provided.
func getTamaId(interaction *discordgo.InteractionCreate) (models.JacuzziId, error) {
	id := discordutil.GetCommandOption(interaction, "id").IntValue()
	if id <= int64(models.NoId) {
		return models.NoId, fmt.Errorf("Tama IDs must be greater than %d.", models.NoId)
	}
	return models.JacuzziId(id), nil
}

// Get a Tama that must be owned by the user running the command. The action is what they're trying to do to it, e.g.
// "feed".
func getOwnedTama(
	interaction *discordgo.InteractionCreate,
	id models.JacuzziId,
	action string,
) (*models.Tama, error) {
	ownedTamas, err := db.GetAllTamas(interaction.GuildID, interaction.Member.User.ID, false, false)
	if err != nil {
		return nil, fmt.Errorf("Couldn't fetch all your owned Tamas: %w", err)
	}
	if ownedTamas[id] == nil {
		return nil, fmt.Errorf("You can only %s Tamas that you own.", action)
	}
	return ownedTamas[id], nil
}

// Whether the user typed CONFIRM into the command's "confirm" option.
func isConfirmed(interaction *discordgo.InteractionCreate) bool {
	return discordutil.GetCommandOption(interaction, "confirm").StringValue() == "CONFIRM"
}

const notConfirmedMessage = "You didn't `CONFIRM` the command, so assuming it was an accident."
