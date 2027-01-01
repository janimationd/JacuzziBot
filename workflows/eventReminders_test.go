package workflows

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
)

const discordEpochMs = 1420070400000

var testNow = time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)

// Discord's IDs contain their creation time.
func newEvent(name string, creationTime time.Time, startTime time.Time) *discordgo.GuildScheduledEvent {
	return &discordgo.GuildScheduledEvent{
		ID:                 strconv.FormatInt((creationTime.UnixMilli()-discordEpochMs)<<22, 10),
		Name:               name,
		ScheduledStartTime: startTime,
		Status:             discordgo.GuildScheduledEventStatusScheduled,
	}
}

func setupReminders(t *testing.T, events ...*discordgo.GuildScheduledEvent) *discordtest.FakeDiscord {
	t.Helper()
	fake := discordtest.New(t)
	fake.Session.State.Guilds = []*discordgo.Guild{{ID: discordtest.ServerId, Name: "My_Server"}}
	fake.Events = events
	fake.InterestedUserIds = map[string][]string{}
	for _, event := range events {
		fake.InterestedUserIds[event.ID] = []string{"1", "2", "3"}
	}
	if err := db.SetEventReminderTime(discordtest.ServerId, time.Hour); err != nil {
		t.Fatal(err)
	}
	return fake
}

func expectReminderCounts(t *testing.T, fake *discordtest.FakeDiscord, want map[string]int) {
	t.Helper()
	for _, userId := range []string{"1", "2", "3", "4"} {
		messages := fake.Messages(t, discordtest.DirectMessageChannelId(userId))
		if len(messages) != want[userId] {
			t.Errorf("User %s got %d reminders, want %d", userId, len(messages), want[userId])
		}
	}
}

func TestShouldRemindAboutEvent(t *testing.T) {
	longAgo := testNow.Add(-100 * time.Hour)
	for _, test := range []struct {
		name         string
		creationTime time.Time
		timeLeft     time.Duration
		status       discordgo.GuildScheduledEventStatus
		want         bool
	}{
		{"too early", longAgo, time.Hour + time.Second, discordgo.GuildScheduledEventStatusScheduled, false},
		{"exactly on time", longAgo, time.Hour, discordgo.GuildScheduledEventStatusScheduled, true},
		{"late, e.g. after an outage", longAgo, time.Minute, discordgo.GuildScheduledEventStatusScheduled, true},
		{"already started", longAgo, 0, discordgo.GuildScheduledEventStatusScheduled, false},
		{"started early", longAgo, time.Minute, discordgo.GuildScheduledEventStatusActive, false},
		{"cancelled", longAgo, time.Minute, discordgo.GuildScheduledEventStatusCanceled, false},
		{"created after the reminder time", testNow.Add(-time.Minute), 30 * time.Minute,
			discordgo.GuildScheduledEventStatusScheduled, false},
		{"created before the reminder time", testNow.Add(-time.Hour), 30 * time.Minute,
			discordgo.GuildScheduledEventStatusScheduled, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			event := newEvent("Event", test.creationTime, testNow.Add(test.timeLeft))
			event.Status = test.status
			if got := shouldRemindAboutEvent(event, time.Hour, testNow); got != test.want {
				t.Errorf("Got %t, want %t", got, test.want)
			}
		})
	}
}

func TestSendEventReminders(t *testing.T) {
	soon := newEvent("Game [Night]", testNow.Add(-50*time.Hour), testNow.Add(59*time.Minute))
	later := newEvent("Later", testNow.Add(-51*time.Hour), testNow.Add(5*time.Hour))
	fake := setupReminders(t, soon, later)

	SendEventReminders(fake.Session, testNow)
	expectReminderCounts(t, fake, map[string]int{"1": 1, "2": 1, "3": 1})
	want := fmt.Sprintf("Reminder: **My\\_Server**'s event [\"Game \\[Night\\]\"](https://discord.com/events/%s/%s) "+
		"which you are interested in is starting <t:%d:R>!", discordtest.ServerId, soon.ID, soon.ScheduledStartTime.Unix())
	if got := fake.Messages(t, discordtest.DirectMessageChannelId("1")); !slices.Equal(got, []string{want}) {
		t.Errorf("Reminders = %q, want %q", got, want)
	}

	// Nobody gets reminded twice, and neither does someone who became interested afterwards.
	fake.InterestedUserIds[soon.ID] = []string{"1", "2", "3", "4"}
	SendEventReminders(fake.Session, testNow.Add(time.Minute))
	expectReminderCounts(t, fake, map[string]int{"1": 1, "2": 1, "3": 1})

	// Everyone gets reminded again if it's rescheduled.
	soon.ScheduledStartTime = testNow.Add(10 * time.Hour)
	SendEventReminders(fake.Session, testNow.Add(2*time.Minute))
	expectReminderCounts(t, fake, map[string]int{"1": 1, "2": 1, "3": 1})
	later.Status = discordgo.GuildScheduledEventStatusCanceled
	SendEventReminders(fake.Session, testNow.Add(9*time.Hour))
	expectReminderCounts(t, fake, map[string]int{"1": 2, "2": 2, "3": 2, "4": 1})
}

func TestEventRemindersDisabled(t *testing.T) {
	fake := setupReminders(t, newEvent("Event", testNow.Add(-50*time.Hour), testNow.Add(time.Minute)))
	if err := db.SetEventReminderTime(discordtest.ServerId, 0); err != nil {
		t.Fatal(err)
	}
	SendEventReminders(fake.Session, testNow)
	expectReminderCounts(t, fake, nil)
}

func TestEventRemindersSkipSomeUsers(t *testing.T) {
	fake := setupReminders(t, newEvent("Event", testNow.Add(-50*time.Hour), testNow.Add(time.Minute)))
	// One user's messages can't be delivered, which shouldn't affect anyone else.
	fake.UnreachableUserIds = []string{"1"}
	if err := db.SetOptedOutOfEventReminders(discordtest.ServerId, "2", true); err != nil {
		t.Fatal(err)
	}
	SendEventReminders(fake.Session, testNow)
	// The attempt to message user 1 still counts here.
	expectReminderCounts(t, fake, map[string]int{"1": 1, "3": 1})
}

// The bot was stopped after reminding the first user.
func TestEventRemindersContinueAfterRestart(t *testing.T) {
	event := newEvent("Event", testNow.Add(-50*time.Hour), testNow.Add(time.Minute))
	fake := setupReminders(t, event)
	err := db.StartEventReminder(discordtest.ServerId, event.ID, event.ScheduledStartTime, []string{"1", "2", "3"})
	if err != nil {
		t.Fatal(err)
	}
	userId, err := db.TakeNextUserToRemind(discordtest.ServerId, event.ID, event.ScheduledStartTime)
	if err != nil || userId != "1" {
		t.Fatalf("Next user = %q, %v, want 1", userId, err)
	}
	SendEventReminders(fake.Session, testNow)
	expectReminderCounts(t, fake, map[string]int{"2": 1, "3": 1})
}

func TestOldEventRemindersAreDeleted(t *testing.T) {
	event := newEvent("Event", testNow.Add(-50*time.Hour), testNow.Add(time.Minute))
	fake := setupReminders(t, event)
	for now, want := range map[time.Time]bool{testNow: true, testNow.Add(time.Hour): false} {
		if err := db.StartEventReminder(discordtest.ServerId, event.ID, event.ScheduledStartTime, nil); err != nil {
			t.Fatal(err)
		}
		SendEventReminders(fake.Session, now)
		got, err := db.HasEventReminder(discordtest.ServerId, event.ID, event.ScheduledStartTime)
		if err != nil || got != want {
			t.Errorf("At %s the reminder exists = %t, %v, want %t", now, got, err, want)
		}
	}
}

func TestGetInterestedUserIdsReadsEveryPage(t *testing.T) {
	event := newEvent("Event", testNow, testNow)
	fake := setupReminders(t, event)
	want := []string{}
	for i := range 250 {
		want = append(want, fmt.Sprintf("%04d", i))
	}
	fake.InterestedUserIds[event.ID] = want
	got, err := getInterestedUserIds(fake.Session, discordtest.ServerId, event.ID)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Got %d users, %v, want %d", len(got), err, len(want))
	}
}
