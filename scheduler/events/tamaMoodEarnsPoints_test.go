package events

import (
	"os"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/session"
	"github.com/janimationd/JacuzziBot/models"
)

func TestTamaMoodEarnsPointsInEveryServer(t *testing.T) {
	// Run in a temporary directory, so we can't touch the real databases.
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}

	storeTama := func(serverId string, mood models.Mood) {
		t.Helper()
		if err := db.RegisterTamaChannel(serverId, "channel"); err != nil {
			t.Fatal(err)
		}
		err := db.StoreTama(serverId, "channel", &models.Tama{
			Id:           1,
			Owner:        "owner",
			Mood:         mood,
			HatchedTime:  time.Now().Unix(),
			EggCareCount: constants.EggCareHatchThreshold,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	storeTama("unhappy", 0)
	// A file that isn't a database, so fetching its Tamas fails
	if err := os.WriteFile("db/corrupt.db", make([]byte, 65536), 0600); err != nil {
		t.Fatal(err)
	}
	storeTama("happy", models.TamaMajorPointActionMoodThreshold)

	oldHandle := session.Handle
	t.Cleanup(func() { session.Handle = oldHandle })
	session.Handle = &discordgo.Session{State: discordgo.NewState()}
	// The server that earns points comes after all of the ones that don't.
	for _, serverId := range []string{"no-minigame", "corrupt", "unhappy", "happy"} {
		session.Handle.State.Guilds = append(session.Handle.State.Guilds, &discordgo.Guild{ID: serverId})
	}

	TamaMoodEarnsPointsHandler(&TamaMoodEarnsPointsAwarder, time.Now())

	for serverId, want := range map[string]float64{
		"happy":   constants.TamaHourlyMajorPointActionReward,
		"unhappy": 0,
	} {
		user, err := db.GetUser(serverId, "owner")
		if err != nil {
			t.Fatal(err)
		}
		if user.Points != want {
			t.Errorf("Owner in server %q has %v points, want %v", serverId, user.Points, want)
		}
	}
}
