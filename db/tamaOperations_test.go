package db

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
)

func mustGetTama(t *testing.T, id models.JacuzziId) *models.Tama {
	t.Helper()
	tama, err := GetTama(testServerId, id)
	if err != nil {
		t.Fatal(err)
	}
	return tama
}

func newHatchedTama(id models.JacuzziId) *models.Tama {
	return &models.Tama{
		Id:             id,
		HatchedTime:    time.Now().Unix(),
		LastFeedTime:   time.Now().Unix(),
		EggCareCount:   constants.EggCareHatchThreshold,
		Relationships:  map[models.JacuzziId]models.RelationshipScore{},
		PositiveTraits: utils.NewSet[models.PositiveTrait](),
		NegativeTraits: utils.NewSet[models.NegativeTrait](),
		Parents:        utils.NewSet[models.JacuzziId](),
		Children:       utils.NewSet[models.JacuzziId](),
	}
}

func TestTamaSettings(t *testing.T) {
	useTempDb(t)
	if got := GetTamaChannel(testServerId); got != "" {
		t.Errorf("Channel = %q, want none", got)
	}
	if err := StoreTama(testServerId, testChannelId, &models.Tama{Id: 1}); err == nil {
		t.Error("Storing without a registered channel should fail")
	}
	if err := RegisterTamaChannel(testServerId, testChannelId); err != nil {
		t.Fatal(err)
	}
	if err := RegisterTamaChannel(testServerId, "other"); err == nil {
		t.Error("Registering a second channel should fail")
	}
	if got := GetTamaChannel(testServerId); got != testChannelId {
		t.Errorf("Channel = %q, want %q", got, testChannelId)
	}
	if err := StoreTama(testServerId, "other", &models.Tama{Id: 1}); err == nil {
		t.Error("Storing from another channel should fail")
	}

	if got := GetTamaMinigameRole(testServerId); got != "" {
		t.Errorf("Role = %q, want none", got)
	}
	if err := RegisterTamaMinigameRole(testServerId, "role"); err != nil {
		t.Fatal(err)
	}
	if err := RegisterTamaMinigameRole(testServerId, "other"); err == nil {
		t.Error("Registering a second role should fail")
	}
	if got := GetTamaMinigameRole(testServerId); got != "role" {
		t.Errorf("Role = %q, want %q", got, "role")
	}
}

func TestMissingTama(t *testing.T) {
	useTempDb(t)
	check := func() {
		t.Helper()
		_, getErr := GetTama(testServerId, 9)
		_, ownerErr := ChangeTamaOwner(testServerId, 9, "a", true)
		_, nameErr := NameTama(testServerId, 9, "a")
		_, _, _, careErr := CareForTama(testServerId, 9, time.UTC)
		_, _, feedErr := FeedTama(testServerId, 9, "user", 0, time.UTC)
		_, deathErr := TamaReactToDeath(testServerId, 9, 1)
		_, hungerErr := TamaReactToHunger(testServerId, 9, time.UTC)
		_, instigatorErr := TamaInteract(testServerId, 9, 1, "")
		_, targetErr := TamaInteract(testServerId, 1, 9, "")
		for i, err := range []error{getErr, ownerErr, nameErr, careErr, feedErr, deathErr, hungerErr, instigatorErr, targetErr} {
			if err == nil {
				t.Errorf("Operation %d should fail on a missing Tama", i)
			}
		}
	}
	check()
	storeTestTamas(t, newHatchedTama(1))
	check()
}

func TestCareAndFeed(t *testing.T) {
	useTempDb(t)
	hungry := newHatchedTama(2)
	hungry.LastHunger = 2
	dead := newHatchedTama(3)
	dead.Mood = -models.TamaMoodLimit
	egg := newHatchedTama(1)
	egg.HatchedTime = 0
	egg.EggCareCount = constants.EggCareHatchThreshold - 1
	storeTestTamas(t, egg, hungry, dead)

	if _, _, hatched, err := CareForTama(testServerId, 1, time.UTC); err != nil || !hatched {
		t.Errorf("Egg hatched = %t, %v, want it to hatch", hatched, err)
	}
	if !mustGetTama(t, 1).HasHatched() {
		t.Error("The hatching wasn't stored")
	}
	if _, _, _, err := CareForTama(testServerId, 1, time.UTC); err == nil || !strings.Contains(err.Error(), "cooling down") {
		t.Errorf("err = %v, want a cooldown error", err)
	}
	if _, mood, hatched, err := CareForTama(testServerId, 2, time.UTC); err != nil || hatched || mood.FinalDelta != 1 {
		t.Errorf("Caring gave %+v, %t, %v, want +1 mood", mood, hatched, err)
	}

	if _, _, err := FeedTama(testServerId, 2, "user", 10, time.UTC); err == nil {
		t.Error("Feeding without enough points should fail")
	}
	if got := mustGetTama(t, 2); got.LastHunger != 2 {
		t.Errorf("Hunger = %d, want 2 since the food wasn't paid for", got.LastHunger)
	}
	if _, err := ModifyUserPoints(testServerId, "user", 15); err != nil {
		t.Fatal(err)
	}
	if _, user, err := FeedTama(testServerId, 2, "user", 10, time.UTC); err != nil || user.Points != 5 {
		t.Fatalf("Got %+v, %v, want 5 points left", user, err)
	}
	if got := mustGetTama(t, 2); got.Mood != 1 || got.LastHunger >= 2 {
		t.Errorf("Mood = %d, hunger = %d, want mood 1 and less hunger", got.Mood, got.LastHunger)
	}
	if _, _, _, err := CareForTama(testServerId, 3, time.UTC); err == nil {
		t.Error("Caring for a dead Tama should fail")
	}
	if _, _, err := FeedTama(testServerId, 3, "user", 5, time.UTC); err == nil || !strings.Contains(err.Error(), "dead") {
		t.Errorf("err = %v, want it to say the Tama is dead", err)
	}
	checkUser(t, models.User{UserId: "user", Points: 5})
}

func TestOwnershipAndTransfers(t *testing.T) {
	useTempDb(t)
	owned := newHatchedTama(1)
	owned.Owner = "a"
	dead := newHatchedTama(3)
	dead.Mood = -models.TamaMoodLimit
	storeTestTamas(t, owned, &models.Tama{Id: 2, Owner: "b"}, dead)

	if _, err := ChangeTamaOwner(testServerId, 1, "b", false); err == nil {
		t.Error("Taking an owned Tama should fail")
	}
	for _, test := range []struct {
		owner              string
		aliveOnly, hatched bool
		want               int
	}{{"", false, false, 3}, {"", true, false, 2}, {"", true, true, 1}, {"b", false, false, 1}, {"c", false, false, 0}} {
		tamas, err := GetAllTamas(testServerId, test.owner, test.aliveOnly, test.hatched)
		if err != nil || len(tamas) != test.want {
			t.Errorf("GetAllTamas(%+v) gave %d Tamas, %v", test, len(tamas), err)
		}
	}
	if _, err := ChangeTamaOwner(testServerId, 1, "b", true); err != nil {
		t.Error(err)
	}
	if got := mustGetTama(t, 1).Owner; got != "b" {
		t.Errorf("Owner = %q, want b", got)
	}

	if err := DeleteTamaTransfer(testServerId, 1); err == nil {
		t.Error("Deleting should fail before any transfers exist")
	}
	if _, err := CreateTamaTransfer(testServerId, 1, "b", "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTamaTransfer(testServerId, 1, "b", "d"); err == nil {
		t.Error("A second transfer of the same Tama should fail")
	}
	want := models.TamaTransfer{TamaId: 1, OldOwnerId: "b", NewOwnerId: "c"}
	if got, err := GetTamaTransfer(testServerId, 1); err != nil || got == nil || *got != want {
		t.Errorf("Transfer = %+v, %v, want %+v", got, err, want)
	}
	if err := DeleteTamaTransfer(testServerId, 1); err != nil {
		t.Error(err)
	}
	if got, err := GetTamaTransfer(testServerId, 1); err != nil || got != nil {
		t.Errorf("Transfer = %+v, %v, want none", got, err)
	}
}

func TestReactToDeathAndInteract(t *testing.T) {
	useTempDb(t)
	lover := newHatchedTama(1)
	lover.Relationships = map[models.JacuzziId]models.RelationshipScore{2: 3, 3: 1}
	lover.LoveTarget = 2
	storeTestTamas(t, lover, newHatchedTama(2), newHatchedTama(3))

	result, err := TamaReactToDeath(testServerId, 1, 2)
	if err != nil || !result.WasInLove || result.FinalMoodDelta != -9 {
		t.Errorf("Reaction = %+v, %v, want -9 mood and in love", result, err)
	}
	got := mustGetTama(t, 1)
	if got.Mood != -9 || got.LoveTarget != models.NoId ||
		!maps.Equal(got.Relationships, map[models.JacuzziId]models.RelationshipScore{3: 1}) {
		t.Errorf("Stored Tama = %+v", got)
	}

	// Interactions are random, but every kind changes at least one relationship between the two.
	interaction, err := TamaInteract(testServerId, 2, 3, "")
	if err != nil || !strings.Contains(interaction.Summary, "#2") {
		t.Errorf("Interaction = %+v, %v", interaction, err)
	}
	if mustGetTama(t, 2).Relationships[3] == 0 && mustGetTama(t, 3).Relationships[2] == 0 {
		t.Error("The interaction wasn't stored")
	}
}

func TestBackupWipeRestore(t *testing.T) {
	useTempDb(t)
	storeTestTamas(t, newHatchedTama(1))
	backup, err := BackupTamaBuckets(testServerId)
	if err != nil {
		t.Fatal(err)
	}
	if err := WipeTamaBuckets(testServerId); err != nil {
		t.Fatal(err)
	}
	if tamas, _ := GetAllTamas(testServerId, "", false, false); len(tamas) != 0 || GetTamaChannel(testServerId) != "" {
		t.Error("The wipe left data behind")
	}
	if err := RestoreTamaBucketsFromBackup(testServerId, backup); err != nil {
		t.Fatal(err)
	}
	mustGetTama(t, 1)
	if got := GetTamaChannel(testServerId); got != testChannelId {
		t.Errorf("Channel = %q, want %q", got, testChannelId)
	}
	if err := RestoreTamaBucketsFromBackup(testServerId, "nonsense"); err == nil {
		t.Error("Restoring a backup that doesn't exist should fail")
	}
}

func TestBuyTama(t *testing.T) {
	useTempDb(t)
	if err := RegisterTamaChannel(testServerId, testChannelId); err != nil {
		t.Fatal(err)
	}
	if _, err := ModifyUserPoints(testServerId, "user", 150); err != nil {
		t.Fatal(err)
	}

	// Failed purchases don't cost anything or use up an ID.
	if _, err := BuyTama(testServerId, "other", &models.Tama{Owner: "user"}, 100); err == nil {
		t.Error("Buying from another channel should fail")
	}
	if _, err := BuyTama(testServerId, testChannelId, &models.Tama{Owner: "user"}, 200); err == nil {
		t.Error("Buying without enough points should fail")
	}
	checkUser(t, models.User{UserId: "user", Points: 150})

	tama := &models.Tama{Owner: "user"}
	if user, err := BuyTama(testServerId, testChannelId, tama, 100); err != nil || user.Points != 50 || tama.Id != 1 {
		t.Errorf("Got %+v, ID %d, %v, want 50 points left and ID 1", user, tama.Id, err)
	}
	checkUser(t, models.User{UserId: "user", Points: 50})
	if got := mustGetTama(t, 1).Owner; got != "user" {
		t.Errorf("Owner = %q, want user", got)
	}
}

func TestSellTama(t *testing.T) {
	useTempDb(t)
	tama := newHatchedTama(1)
	tama.Owner = "new-owner"
	tama.HatchedTime -= 10 * 24 * 60 * 60
	storeTestTamas(t, tama)

	// E.g. they transferred it before confirming the sale.
	if _, err := SellTama(testServerId, "old-owner", 1); err == nil {
		t.Error("Selling someone else's Tama should fail")
	}
	mustGetTama(t, 1)

	result, err := SellTama(testServerId, "new-owner", 1)
	if err != nil || result.Owner.Points <= 0 {
		t.Fatalf("Got %+v, %v, want the owner to be paid", result.Owner, err)
	}
	checkUser(t, result.Owner)
	if _, err := SellTama(testServerId, "new-owner", 1); err == nil {
		t.Error("Selling it twice should fail")
	}
	checkUser(t, result.Owner)
}
