package tamas

import (
	"os"
	"testing"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/models"
	"go.etcd.io/bbolt"
)

func TestSellTamaWorkflowReportsFailedDelete(t *testing.T) {
	const serverId, channelId, userId = "test-server", "test-channel", "test-user"

	// Run in a temporary directory, so we can't touch the real databases.
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}
	if err := db.RegisterTamaChannel(serverId, channelId); err != nil {
		t.Fatal(err)
	}
	tama, err := makeTamaEgg(serverId)
	if err != nil {
		t.Fatal(err)
	}
	tama.Owner = userId
	if err := db.StoreTama(serverId, channelId, &tama); err != nil {
		t.Fatal(err)
	}

	// Another Tama with corrupt data makes the delete fail after the payout has succeeded.
	bolt, err := bbolt.Open("db/"+serverId+".db", 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = bolt.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket([]byte("Tamas")).Put(models.BytesFromJacuzziId(tama.Id+1), []byte("not json"))
	})
	bolt.Close()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := SellTamaWorkflow(serverId, userId, tama.Id); err == nil {
		t.Error("Expected an error when the Tama couldn't be deleted")
	}
	if _, err := db.GetTama(serverId, tama.Id); err != nil {
		t.Errorf("The Tama should still exist: %s", err)
	}
	user, err := db.GetUser(serverId, userId)
	if err != nil {
		t.Fatal(err)
	}
	if user.Points != 0 {
		t.Errorf("User has %v points, want the payout reversed to 0", user.Points)
	}
}
