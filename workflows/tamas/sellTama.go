package tamas

import (
	"log"
	"time"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/models"
)

// Sell a Tama. Deletes it from the game database and pays out the owner based on its sell value.
func SellTamaWorkflow(serverId string, userId string, tamaId models.JacuzziId) (db.SellTamaResult, error) {
	result, err := db.SellTama(serverId, userId, tamaId)
	if err == nil {
		log.Printf("Sold tama:\n\n%s\n", GetTamaStatus(result.DeletedTama, time.UTC, ""))
	}
	return result, err
}
