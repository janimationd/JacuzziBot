package tama

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/models"
)

func nextUTCTime(t time.Time, hour int, minute int) time.Time {
	candidate := time.Date(t.Year(), t.Month(), t.Day(), hour, minute, 0, 0, time.UTC)
	if !candidate.After(t) {
		candidate = candidate.Add(24 * time.Hour)
	}
	return candidate
}

// Schedule a UTC time each day during which the Tamas will play with each other.
var ScheduleTamaPlaytime = discordutil.SlashCommand{
	Command: &discordgo.ApplicationCommand{
		Name:        "schedule-tama-playtime",
		Description: "Schedule a UTC time (hour:min) each day during which the Tamas will play with each other.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "hour",
				Description: "The UTC hour each day when the tamas will play with each other.",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "minute",
				Description: "The UTC minute of the specified hour when the tamas will play with each other.",
				Required:    true,
			},
		},
		DefaultMemberPermissions: &manageGuildPerms,
	},
	Handler: func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		message, err := scheduleTamaPlaytime(interaction)
		if err != nil {
			message = err.Error()
		}
		discordutil.ReplyPrivately(session, interaction, message)
	},
}

func scheduleTamaPlaytime(interaction *discordgo.InteractionCreate) (string, error) {
	hour := discordutil.GetCommandOption(interaction, "hour").IntValue()
	minute := discordutil.GetCommandOption(interaction, "minute").IntValue()
	serverId := interaction.GuildID

	if hour < 0 || hour > 23 {
		return "", errors.New("You must choose a valid UTC hour [0-23].")
	}
	if minute < 0 || minute > 59 {
		return "", errors.New("You must choose a valid UTC minute [0-59].")
	}
	if err := checkAdminChannel(interaction); err != nil {
		return "", err
	}

	payloadBytes, err := json.Marshal(models.TamaPlaytimePayload{
		ServerId: serverId,
	})
	if err != nil {
		return "", fmt.Errorf("Couldn't marshall TamaPlaytimePayload to JSON: %w", err)
	}

	// Events are non-server-specific, so to uniquely identify them we need to include the server ID.
	// We also use the hour and minute so that two events cannot be accidentally put onto the same time.
	eventId := fmt.Sprintf("TamaPlaytime-%s-%02d:%02d", serverId, hour, minute)
	event := models.ScheduledEvent{
		ID:       eventId,
		NextTime: nextUTCTime(time.Now(), int(hour), int(minute)),
		// We explicitly ignore leap seconds, so as the years go on this may drift by a few seconds. Big whoop.
		Interval:            24 * time.Hour,
		Handler:             "TamaPlaytimeHandler",
		RestartGapTolerance: 1 * time.Hour,
		Payload:             payloadBytes,
	}

	// Overwrite any existing event at this time (true)
	if _, err = db.ScheduleEvent(&event, true); err != nil {
		return "", fmt.Errorf("Failed to register event %s: %w", eventId, err)
	}
	return fmt.Sprintf("Tama Playtime event scheduled with ID: `%s`", eventId), nil
}
