package tamas

import (
	"os"
	"strings"
	"testing"

	"github.com/janimationd/JacuzziBot/db"
)

func TestTransferTamaWorkflowWithoutPendingTransfer(t *testing.T) {
	const serverId = "test-server"

	// Run in a temporary directory, so we can't touch the real databases.
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("db", 0755); err != nil {
		t.Fatal(err)
	}

	// No transfer has ever been created on this server, so the lookup itself fails.
	if _, err := TransferTamaWorkflow(serverId, 1, "new-owner", nil, nil); err == nil {
		t.Error("Expected an error when the transfer lookup fails")
	}

	// Other transfers exist, but not for this Tama.
	if _, err := db.CreateTamaTransfer(serverId, 2, "old-owner", "new-owner"); err != nil {
		t.Fatal(err)
	}
	_, err := TransferTamaWorkflow(serverId, 1, "new-owner", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no pending transfer") {
		t.Errorf("err = %v, want it to say there's no pending transfer", err)
	}
}
