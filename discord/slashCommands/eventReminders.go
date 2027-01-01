package slashCommands

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/utils"
)

// Admins can have everyone who's interested in a Discord event be reminded before it starts.
var EnableEventReminders = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "enable-event-reminders",
		Description: "Remind people by direct message before the server events they're interested in.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "time-before",
				Description: "How long before each event to remind people: X minutes|X hours|X days|X weeks",
				Required:    true,
				MaxLength:   32,
			},
		},
		DefaultMemberPermissions: &perms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := enableEventReminders(session, interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func enableEventReminders(session *discordgo.Session, interaction *discordgo.InteractionCreate) (string, error) {
	input := strings.TrimSpace(discordutil.GetCommandOption(interaction, "time-before").StringValue())
	timeBefore, err := utils.ParseDuration(input)
	if err != nil {
		return "", fmt.Errorf("%w. Use something like `30 minutes`, `1 hour`, or `2 days`.", err)
	}
	if timeBefore < constants.MinEventReminderTime || timeBefore > constants.MaxEventReminderTime {
		return "", errors.New("The time must be between 5 minutes and 31 days.")
	}

	// Find out now if we aren't able to see the events, instead of silently never reminding anyone.
	if _, err = session.GuildScheduledEvents(interaction.GuildID, false); err != nil {
		log.Printf("Couldn't fetch events of server %s: %s\n", interaction.GuildID, err.Error())
		return "", errors.New("Couldn't fetch this server's events, so reminders weren't enabled" +
			constants.ErrorReportMessageSuffix)
	}

	if err = db.SetEventReminderTime(interaction.GuildID, timeBefore); err != nil {
		return "", fmt.Errorf("Couldn't enable event reminders: %w", err)
	}
	return fmt.Sprintf("Event reminders are on! Everyone who's interested in an event will get a direct message "+
		"%s before it starts.\n"+
		"- If an event is already starting sooner than that, its reminders will be sent within a minute.\n"+
		"- Events that are created with less time than that left won't have reminders.\n"+
		"- Run this command again to change the time, or `/disable-event-reminders` to turn them off.", input), nil
}

var DisableEventReminders = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:                     "disable-event-reminders",
		Description:              "Stop reminding people about the server events they're interested in.",
		DefaultMemberPermissions: &perms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message := "Event reminders are off."
		if err := db.SetEventReminderTime(interaction.GuildID, 0); err != nil {
			message = fmt.Sprintf("Couldn't disable event reminders: %s", err.Error())
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}
