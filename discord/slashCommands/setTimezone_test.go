package slashCommands

import (
	"strings"
	"testing"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
)

func TestSetTimezone(t *testing.T) {
	for _, test := range []struct {
		city string
		// Empty if it should be refused
		want string
	}{
		{"Los_Angeles", "America/Los_Angeles"},
		{"Los Angeles", "America/Los_Angeles"},
		{"Nope", ""},
		{" ", ""},
		{"../UTC", ""},
	} {
		t.Run(test.city, func(t *testing.T) {
			fake := discordtest.New(t)
			SetTimezone.Handler(fake.Session, discordtest.Command(discordtest.UserId,
				discordtest.StringOption("region", "America"), discordtest.StringOption("city", test.city)))

			user, err := db.GetUser(discordtest.ServerId, discordtest.UserId)
			if err != nil {
				t.Fatal(err)
			}
			if user.Timezone != test.want {
				t.Errorf("Timezone = %q, want %q", user.Timezone, test.want)
			}
			wantReply := "Successfully configured"
			if test.want == "" {
				wantReply = "isn't a timezone that I know"
			}
			responses := fake.Responses(t)
			if len(responses) != 1 || !strings.Contains(responses[0].Content, wantReply) {
				t.Errorf("Responses = %v, want one containing %q", responses, wantReply)
			}
		})
	}
}
