package db

import (
	"fmt"

	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	bolt "go.etcd.io/bbolt"
)

var predictionTable = table[models.Prediction]{bucketName: "predictions", noun: "Prediction"}

func StorePrediction(serverId string, prediction *models.Prediction) error {
	return updateServer(serverId, func(tx *bolt.Tx) error {
		return predictionTable.put(tx, models.BytesFromJacuzziId(prediction.Id), prediction)
	})
}

func GetPrediction(serverId string, predictionId models.JacuzziId) (*models.Prediction, error) {
	var prediction *models.Prediction
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		var err error
		prediction, err = predictionTable.getById(tx, predictionId)
		return err
	})
	return prediction, err
}

func PlaceBetOnPrediction(
	serverId string,
	predictionId models.JacuzziId,
	userId string,
	bet models.PredictionBet,
) (*models.Prediction, error) {
	return predictionTable.modifyById(serverId, predictionId, func(prediction *models.Prediction) error {
		existingWager := prediction.Bets[userId].Wager
		if existingWager != 0 {
			return fmt.Errorf("You have already bet %s point%s on outcome %c of this prediction and cannot bet again.",
				utils.FormatUIFloat(existingWager), utils.Plural(existingWager), prediction.Bets[userId].OutcomeId)
		}
		prediction.Bets[userId] = bet
		return nil
	})
}

func RaiseBetOnPrediction(
	serverId string,
	predictionId models.JacuzziId,
	userId string,
	wager float64,
) (*models.Prediction, error) {
	return predictionTable.modifyById(serverId, predictionId, func(prediction *models.Prediction) error {
		// Modify wager and then store back to map (no map entry rvalues smh)
		bet := prediction.Bets[userId]
		if bet.Wager == 0 {
			return fmt.Errorf("You haven't bet on this prediction yet, so you can't raise your wager.")
		}
		bet.Wager += wager
		prediction.Bets[userId] = bet
		return nil
	})
}

func ResolvePrediction(
	serverId string,
	predictionId models.JacuzziId,
	winningOutcomeId rune,
) (*models.Prediction, error) {
	return predictionTable.modifyById(serverId, predictionId, func(prediction *models.Prediction) error {
		prediction.Resolved = true
		prediction.WinningOutcomeId = winningOutcomeId
		return nil
	})
}

func CancelPrediction(serverId string, predictionId models.JacuzziId) (*models.Prediction, error) {
	return predictionTable.modifyById(serverId, predictionId, func(prediction *models.Prediction) error {
		prediction.ManuallyCancelled = true
		return nil
	})
}
