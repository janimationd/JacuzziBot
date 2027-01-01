package slashCommands

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/discord/discordtest"
	"github.com/janimationd/JacuzziBot/models"
)

func expectUser(t *testing.T, wantPoints float64, wantFlair models.FlairLevel) {
	t.Helper()
	user, err := db.GetUser(discordtest.ServerId, discordtest.UserId)
	if err != nil {
		t.Fatal(err)
	}
	if user.Points != wantPoints || user.Flair != wantFlair {
		t.Errorf("User has %v points and flair %d, want %v and %d", user.Points, user.Flair, wantPoints, wantFlair)
	}
}

func TestChangeFlair(t *testing.T) {
	fake := discordtest.New(t)
	cost := models.FlairProps[models.Adherent].TotalPointCost
	if _, err := db.ModifyUserPoints(discordtest.ServerId, discordtest.UserId, cost+1); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		name       string
		run        func()
		want       string
		wantPoints float64
		wantFlair  models.FlairLevel
	}{
		{"nothing to downgrade", func() {
			DowngradeFlair.Handler(fake.Session, discordtest.Command(discordtest.UserId))
		}, "You don't have any flair to downgrade", cost + 1, models.FlairNone},
		{"upgrade prompt", func() {
			UpgradeFlair.Handler(fake.Session, discordtest.Command(discordtest.UserId))
		}, "Confirm upgrade?", cost + 1, models.FlairNone},
		{"upgrade", func() {
			handleUpgradeFlairConfirm(fake.Session, discordtest.Button(discordtest.UserId,
				fmt.Sprintf("%s|%d", upgradeFlairConfirmId, models.Adherent)))
		}, "Done!", 1, models.Adherent},
		{"can't afford the next level", func() {
			UpgradeFlair.Handler(fake.Session, discordtest.Command(discordtest.UserId))
		}, "but you only have 1!", 1, models.Adherent},
		{"upgrade twice from the same prompt", func() {
			handleUpgradeFlairConfirm(fake.Session, discordtest.Button(discordtest.UserId,
				fmt.Sprintf("%s|%d", upgradeFlairConfirmId, models.Adherent)))
		}, "Your flair level is different", 1, models.Adherent},
		{"downgrade prompt", func() {
			DowngradeFlair.Handler(fake.Session, discordtest.Command(discordtest.UserId))
		}, "Confirm downgrade?", 1, models.Adherent},
		{"downgrade", func() {
			handleDowngradeFlairConfirm(fake.Session, discordtest.Button(discordtest.UserId,
				fmt.Sprintf("%s|%d", downgradeFlairConfirmId, models.FlairNone)))
		}, "Done!", cost + 1, models.FlairNone},
	} {
		t.Run(step.name, func(t *testing.T) {
			fake.Requests = nil
			step.run()
			responses := fake.Responses(t)
			if len(responses) != 1 || !strings.Contains(responses[0].Content, step.want) {
				t.Errorf("Responses = %v, want one containing %q", responses, step.want)
			}
			expectUser(t, step.wantPoints, step.wantFlair)
		})
	}
}
