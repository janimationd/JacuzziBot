package db

import (
	"maps"
	"os"
	"testing"
	"time"

	"github.com/janimationd/JacuzziBot/models"
)

const testServerId = "test-server"
const testChannelId = "test-channel"

// Run the test in a temporary directory, so it can't touch the real databases.
func useTempDb(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(dbPath, 0755); err != nil {
		t.Fatal(err)
	}
}

func storeTestTamas(t *testing.T, tamas ...*models.Tama) {
	t.Helper()
	if err := RegisterTamaChannel(testServerId, testChannelId); err != nil {
		t.Fatal(err)
	}
	for _, tama := range tamas {
		if err := StoreTama(testServerId, testChannelId, tama); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNameTamaKeepsOwnRelationships(t *testing.T) {
	useTempDb(t)
	want := map[models.JacuzziId]models.RelationshipScore{2: 1}
	storeTestTamas(t,
		&models.Tama{Id: 1, Name: "old", Relationships: maps.Clone(want)},
		&models.Tama{Id: 2, Name: "other", Relationships: map[models.JacuzziId]models.RelationshipScore{1: 5, 3: -4}},
	)

	if _, err := NameTama(testServerId, 1, "new"); err != nil {
		t.Fatal(err)
	}

	got, err := GetTama(testServerId, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "new" {
		t.Errorf("Name = %q, want %q", got.Name, "new")
	}
	if !maps.Equal(got.Relationships, want) {
		t.Errorf("Relationships = %v, want %v", got.Relationships, want)
	}
}

func TestNameTamaRejectsDuplicateName(t *testing.T) {
	useTempDb(t)
	storeTestTamas(t, &models.Tama{Id: 1, Name: "old"}, &models.Tama{Id: 2, Name: "taken"})

	if _, err := NameTama(testServerId, 1, "taken"); err == nil {
		t.Error("Expected an error when the name is already in use")
	}
}

func TestSellTamaUpdatesAllOthers(t *testing.T) {
	useTempDb(t)
	const numTamas = 50
	const deletedId = models.JacuzziId(25)
	const loverId = models.JacuzziId(30)
	var tamas []*models.Tama
	for id := models.JacuzziId(1); id <= numTamas; id++ {
		tama := &models.Tama{
			Id:            id,
			Owner:         "owner",
			Relationships: map[models.JacuzziId]models.RelationshipScore{deletedId: 3, 100: 2},
		}
		if id == loverId {
			tama.LoveTarget = deletedId
		}
		tamas = append(tamas, tama)
	}
	storeTestTamas(t, tamas...)

	result, err := SellTama(testServerId, "owner", deletedId)
	if err != nil {
		t.Fatal(err)
	}
	if result.LoveTargetTama == nil || result.LoveTargetTama.Id != loverId {
		t.Errorf("LoveTargetTama = %v, want Tama %d", result.LoveTargetTama, loverId)
	}

	remaining, err := GetAllTamas(testServerId, "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != numTamas-1 || remaining[deletedId] != nil {
		t.Errorf("Got %d Tamas (deleted one present: %t), want %d without it",
			len(remaining), remaining[deletedId] != nil, numTamas-1)
	}
	want := map[models.JacuzziId]models.RelationshipScore{100: 2}
	for id, tama := range remaining {
		if !maps.Equal(tama.Relationships, want) {
			t.Errorf("Tama %d relationships = %v, want %v", id, tama.Relationships, want)
		}
		if tama.LoveTarget != models.NoId {
			t.Errorf("Tama %d is still in love with %d", id, tama.LoveTarget)
		}
	}
}

func TestTamaReactToHunger(t *testing.T) {
	// Use a timezone where it's currently about noon, so the test can't straddle midnight.
	now := time.Now().UTC()
	noonZone := time.FixedZone("noon", (12-now.Hour())*60*60)

	tests := []struct {
		name     string
		hunger   models.Hunger
		wantMood models.Mood
	}{
		{"already fed today", 0, 3},
		{"fed yesterday", 1, 3},
		{"missed two days", 3, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			useTempDb(t)
			storeTestTamas(t, &models.Tama{Id: 1, Mood: 3, LastHunger: test.hunger, LastFeedTime: now.Unix()})

			if _, err := TamaReactToHunger(testServerId, 1, noonZone); err != nil {
				t.Fatal(err)
			}
			got, err := GetTama(testServerId, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got.Mood != test.wantMood {
				t.Errorf("Mood = %d, want %d", got.Mood, test.wantMood)
			}
		})
	}
}
