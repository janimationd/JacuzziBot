package db

import (
	"errors"
	"testing"

	"github.com/janimationd/JacuzziBot/errs"
	"github.com/janimationd/JacuzziBot/models"
)

func checkUser(t *testing.T, want models.User) {
	t.Helper()
	got, err := GetUser(testServerId, want.UserId)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("User = %+v, want %+v", got, want)
	}
}

func TestUserPoints(t *testing.T) {
	useTempDb(t)
	checkUser(t, models.User{UserId: "new"})

	user, err := ModifyUserPoints(testServerId, "user", 50)
	if err != nil || user.Points != 50 {
		t.Fatalf("Got %+v, %v, want 50 points", user, err)
	}
	_, err = ModifyUserPoints(testServerId, "user", -80)
	var insufficient *errs.InsufficientPointsError
	if !errors.As(err, &insufficient) || insufficient.CurrentPoints != 50 || insufficient.RequiredPoints != 80 {
		t.Errorf("err = %v, want InsufficientPointsError for 50 vs 80", err)
	}
	checkUser(t, models.User{UserId: "user", Points: 50})

	if _, err = ModifyUserPointsWithDebt(testServerId, "user", -80, true); err != nil {
		t.Error(err)
	}
	checkUser(t, models.User{UserId: "user", Points: -30})
	// Gaining points is fine even if they're still in debt.
	if _, err = ModifyUserPoints(testServerId, "user", 10); err != nil {
		t.Error(err)
	}
	checkUser(t, models.User{UserId: "user", Points: -20})
}

func TestUserTimezoneAndFlair(t *testing.T) {
	useTempDb(t)
	const none, first = models.FlairNone, models.Adherent
	if _, _, err := ModifyUserFlairLevel(testServerId, "user", none, first); err == nil {
		t.Error("Changing flair should fail when no users exist")
	}
	if _, err := SetUserTimezone(testServerId, "user", "Europe/Paris"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ModifyUserFlairLevel(testServerId, "stranger", none, first); err == nil {
		t.Error("Changing flair should fail for an unknown user")
	}
	if _, _, err := ModifyUserFlairLevel(testServerId, "user", none, first); err == nil {
		t.Error("Upgrading without enough points should fail")
	}
	if _, err := ModifyUserPoints(testServerId, "user", 150); err != nil {
		t.Fatal(err)
	}
	for _, levels := range [][2]models.FlairLevel{{first, none}, {none, none}, {none, models.FlairMax}, {none, -1}} {
		if _, _, err := ModifyUserFlairLevel(testServerId, "user", levels[0], levels[1]); err == nil {
			t.Errorf("Changing flair from %d to %d should fail", levels[0], levels[1])
		}
	}
	checkUser(t, models.User{UserId: "user", Points: 150, Timezone: "Europe/Paris"})

	if _, diff, err := ModifyUserFlairLevel(testServerId, "user", none, first); err != nil || diff != -100 {
		t.Errorf("Upgrade gave %v, %v, want -100", diff, err)
	}
	checkUser(t, models.User{UserId: "user", Points: 50, Timezone: "Europe/Paris", Flair: first})
	if _, diff, err := ModifyUserFlairLevel(testServerId, "user", first, none); err != nil || diff != 100 {
		t.Errorf("Downgrade gave %v, %v, want 100", diff, err)
	}
	checkUser(t, models.User{UserId: "user", Points: 150, Timezone: "Europe/Paris"})
}

func TestGiveAndGamblePoints(t *testing.T) {
	useTempDb(t)
	if _, err := ModifyUserPoints(testServerId, "a", 50); err != nil {
		t.Fatal(err)
	}

	if _, _, err := GivePoints(testServerId, "a", "b", 60); err == nil {
		t.Error("Giving more than they have should fail")
	}
	checkUser(t, models.User{UserId: "a", Points: 50})
	checkUser(t, models.User{UserId: "b"})
	giver, recipient, err := GivePoints(testServerId, "a", "b", 20)
	if err != nil || giver.Points != 30 || recipient.Points != 20 {
		t.Errorf("Got %+v, %+v, %v, want 30 and 20 points", giver, recipient, err)
	}

	if _, err := GamblePoints(testServerId, "a", 40, 80); err == nil {
		t.Error("Wagering more than they have should fail, even if they'd win")
	}
	checkUser(t, models.User{UserId: "a", Points: 30})
	if user, err := GamblePoints(testServerId, "a", 10, 30); err != nil || user.Points != 50 {
		t.Errorf("Got %+v, %v, want 50 points after winning", user, err)
	}
	if user, err := GamblePoints(testServerId, "a", 10, 0); err != nil || user.Points != 40 {
		t.Errorf("Got %+v, %v, want 40 points after losing", user, err)
	}
	checkUser(t, models.User{UserId: "a", Points: 40})
}
