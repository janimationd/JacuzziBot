package tamas

import (
	"time"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
)

// Buy a Tama egg. Creates one from scratch, and deducts the cost of purchase from the user.
func BuyTamaEggWorkflow(serverId string, channelId string, userId string) (models.Tama, models.User, error) {
	tama := models.Tama{
		Owner:          userId,
		PositiveTraits: &utils.Set[models.PositiveTrait]{},
		NegativeTraits: &utils.Set[models.NegativeTrait]{},
		Parents:        &utils.Set[models.JacuzziId]{},
		Children:       &utils.Set[models.JacuzziId]{},
		EggLaidTime:    time.Now().Unix(),
		ServerId:       serverId,
		// Everything else is blank for an egg
	}
	user, err := db.BuyTama(serverId, channelId, &tama, constants.TamaEggPurchaseCost)
	return tama, user, err
}
