package workflows

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// The custom IDs of the button on event reminders. They're followed by the server's ID, since reminders are direct
// messages.
const (
	EventReminderOptOutButtonId = "EventReminder:OptOut"
	EventReminderOptInButtonId  = "EventReminder:OptIn"
)

const eventReminderOptedOutNote = "\n-# You've opted out of event reminders from this server."

// Remind people about every Discord event that's starting soon, in all servers that have reminders enabled. This can
// take a while, since Discord limits how quickly messages can be sent.
func SendEventReminders(session *discordgo.Session, now time.Time) {
	// Copy these so we don't hold onto the lock while sending.
	type server struct{ id, name string }
	servers := []server{}
	session.State.RLock()
	for _, guild := range session.State.Guilds {
		// The details of a server are missing for a moment after connecting, or if it's having an outage.
		if guild.Name != "" {
			servers = append(servers, server{guild.ID, guild.Name})
		}
	}
	session.State.RUnlock()

	for _, server := range servers {
		if err := sendServerEventReminders(session, server.id, server.name, now); err != nil {
			log.Printf("Couldn't send event reminders for server %s: %s\n", server.id, err.Error())
		}
	}
}

func sendServerEventReminders(session *discordgo.Session, serverId string, serverName string, now time.Time) error {
	timeBefore, err := db.GetEventReminderTime(serverId)
	if err != nil || timeBefore == 0 {
		return err
	}
	if err = db.DeleteOldEventReminders(serverId, now); err != nil {
		return err
	}
	events, err := session.GuildScheduledEvents(serverId, false)
	if err != nil {
		return fmt.Errorf("Couldn't fetch events: %w", err)
	}
	for _, event := range events {
		if !shouldRemindAboutEvent(event, timeBefore, now) {
			continue
		}
		if err = sendEventReminder(session, serverId, serverName, event); err != nil {
			// Keep going, since the other events might be fine.
			log.Printf("Couldn't send reminders for event %s: %s\n", event.ID, err.Error())
		}
	}
	return nil
}

func shouldRemindAboutEvent(event *discordgo.GuildScheduledEvent, timeBefore time.Duration, now time.Time) bool {
	reminderTime := event.ScheduledStartTime.Add(-timeBefore)
	if event.Status != discordgo.GuildScheduledEventStatusScheduled ||
		now.Before(reminderTime) || !now.Before(event.ScheduledStartTime) {
		return false
	}
	// Skip events that were created after their reminder time, because usually only the creator would be interested yet.
	creationTime, err := discordgo.SnowflakeTimestamp(event.ID)
	if err != nil {
		log.Printf("Couldn't get creation time of event %s: %s\n", event.ID, err.Error())
		return false
	}
	return creationTime.Before(reminderTime)
}

func getInterestedUserIds(session *discordgo.Session, serverId string, eventId string) ([]string, error) {
	const maxPerPage = 100
	userIds := []string{}
	lastId := ""
	for {
		users, err := session.GuildScheduledEventUsers(serverId, eventId, maxPerPage, false, "", lastId)
		if err != nil {
			return nil, err
		}
		for _, user := range users {
			lastId = user.User.ID
			if !user.User.Bot {
				userIds = append(userIds, user.User.ID)
			}
		}
		if len(users) < maxPerPage {
			return userIds, nil
		}
	}
}

// Remind everyone who's interested in the event. Does nothing if they were already reminded, and continues where it
// left off if the bot was stopped partway through.
func sendEventReminder(
	session *discordgo.Session,
	serverId string,
	serverName string,
	event *discordgo.GuildScheduledEvent,
) error {
	startTime := event.ScheduledStartTime
	started, err := db.HasEventReminder(serverId, event.ID, startTime)
	if err != nil {
		return err
	}
	if !started {
		userIds, err := getInterestedUserIds(session, serverId, event.ID)
		if err != nil {
			return fmt.Errorf("Couldn't fetch interested users: %w", err)
		}
		if err = db.StartEventReminder(serverId, event.ID, startTime, userIds); err != nil {
			return err
		}
		log.Printf("Sending reminders for event %s to %d interested users.\n", event.ID, len(userIds))
	}

	message := &discordgo.MessageSend{
		Content: fmt.Sprintf("Reminder: **%s**'s event [\"%s\"](https://discord.com/events/%s/%s) "+
			"which you are interested in is starting <t:%d:R>!",
			discordutil.EscapeMarkdown(serverName), discordutil.EscapeMarkdown(event.Name),
			serverId, event.ID, startTime.Unix()),
		Components: []discordgo.MessageComponent{eventReminderButton(serverId, false)},
	}
	for {
		userId, err := db.TakeNextUserToRemind(serverId, event.ID, startTime)
		if err != nil || userId == "" {
			return err
		}
		if err = discordutil.SendDirectMessage(session, userId, message); err != nil {
			// This is normal, since people can choose to not allow direct messages.
			log.Printf("Couldn't remind user %s about event %s: %s\n", userId, event.ID, err.Error())
		}
	}
}

func eventReminderButton(serverId string, optedOut bool) discordgo.MessageComponent {
	button := discordgo.Button{
		Label:    "Opt out of reminders from this server",
		Style:    discordgo.DangerButton,
		CustomID: EventReminderOptOutButtonId + "|" + serverId,
	}
	if optedOut {
		button.Label = "Opt back in"
		button.Style = discordgo.SuccessButton
		button.CustomID = EventReminderOptInButtonId + "|" + serverId
	}
	return discordutil.ButtonRow(button)
}

// Get what an event reminder should change to after the user opts out or back in.
func UpdateEventReminder(content string, serverId string, optedOut bool) (string, discordgo.MessageComponent) {
	content = strings.TrimSuffix(content, eventReminderOptedOutNote)
	if optedOut {
		content += eventReminderOptedOutNote
	}
	return content, eventReminderButton(serverId, optedOut)
}
