package db

import (
	"fmt"
	"log"
	"time"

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

// Fails if the prediction is already over. This must be checked in the same transaction that changes the prediction, or
// else two people ending it at the same time could cause it to pay out twice.
func checkNotEnded(prediction *models.Prediction) error {
	if prediction.Resolved || prediction.ManuallyCancelled || prediction.Settled {
		return fmt.Errorf("Sorry, this prediction has already been resolved or cancelled, or it expired.")
	}
	return nil
}

// Take the wager from the user and change their bet with fn.
func wagerOnPrediction(
	serverId string,
	predictionId models.JacuzziId,
	userId string,
	wager float64,
	fn func(prediction *models.Prediction) error,
) (*models.Prediction, models.User, error) {
	var prediction *models.Prediction
	var user models.User

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		user, err = modifyPointsInTx(tx, userId, -wager, false)
		if err != nil {
			return fmt.Errorf("Couldn't place wager: %w", err)
		}
		prediction, err = predictionTable.modifyByIdInTx(tx, predictionId, func(prediction *models.Prediction) error {
			if err := checkNotEnded(prediction); err != nil {
				return err
			}
			return fn(prediction)
		})
		return err
	})

	if err != nil {
		log.Printf("User %s couldn't bet on prediction %d: %s\n", userId, predictionId, err.Error())
		return nil, models.User{}, err
	}
	return prediction, user, nil
}

// Take the wager from the user and place their bet.
func PlaceBetOnPrediction(
	serverId string,
	predictionId models.JacuzziId,
	userId string,
	bet models.PredictionBet,
) (*models.Prediction, models.User, error) {
	return wagerOnPrediction(serverId, predictionId, userId, bet.Wager, func(prediction *models.Prediction) error {
		existingWager := prediction.Bets[userId].Wager
		if existingWager != 0 {
			return fmt.Errorf("You have already bet %s point%s on outcome %c of this prediction and cannot bet again.",
				utils.FormatUIFloat(existingWager), utils.Plural(existingWager), prediction.Bets[userId].OutcomeId)
		}
		prediction.Bets[userId] = bet
		return nil
	})
}

// Take the additional wager from the user and add it to their existing bet.
func RaiseBetOnPrediction(
	serverId string,
	predictionId models.JacuzziId,
	userId string,
	wager float64,
) (*models.Prediction, models.User, error) {
	return wagerOnPrediction(serverId, predictionId, userId, wager, func(prediction *models.Prediction) error {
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

// Points paid to someone when a prediction ended.
type PredictionPayout struct {
	Amount float64
	// The user after being paid
	User models.User
}

// Pay everyone the given amounts (indexed by user ID).
func payUsersInTx(tx *bolt.Tx, amounts map[string]float64) (map[string]PredictionPayout, error) {
	payouts := map[string]PredictionPayout{}
	for userId, amount := range amounts {
		user, err := modifyPointsInTx(tx, userId, amount, false)
		if err != nil {
			return nil, fmt.Errorf("Couldn't pay <@%s>: %w", userId, err)
		}
		payouts[userId] = PredictionPayout{Amount: amount, User: user}
	}
	return payouts, nil
}

// End the prediction with endIt (unless it returns an error), and pay everyone the amounts returned by getPayouts
// (indexed by user ID).
func endPrediction(
	serverId string,
	predictionId models.JacuzziId,
	endIt func(prediction *models.Prediction) error,
	getPayouts func(prediction *models.Prediction) map[string]float64,
) (*models.Prediction, map[string]PredictionPayout, error) {
	var prediction *models.Prediction
	var payouts map[string]PredictionPayout

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		prediction, err = predictionTable.modifyByIdInTx(tx, predictionId, func(prediction *models.Prediction) error {
			if err := checkNotEnded(prediction); err != nil {
				return err
			}
			prediction.Settled = true
			return endIt(prediction)
		})
		if err != nil {
			return err
		}
		payouts, err = payUsersInTx(tx, getPayouts(prediction))
		return err
	})

	if err != nil {
		log.Printf("Couldn't end prediction %d: %s\n", predictionId, err.Error())
		return nil, nil, err
	}
	return prediction, payouts, nil
}

// Get everyone's wagers, indexed by user ID.
func getAllWagers(prediction *models.Prediction) map[string]float64 {
	wagers := map[string]float64{}
	for userId, bet := range prediction.Bets {
		wagers[userId] = bet.Wager
	}
	return wagers
}

// Resolve the prediction, and pay the winners their wager plus their winnings. Returns the payouts indexed by user ID.
func ResolvePrediction(
	serverId string,
	predictionId models.JacuzziId,
	winningOutcomeId rune,
) (*models.Prediction, map[string]PredictionPayout, error) {
	return endPrediction(serverId, predictionId,
		func(prediction *models.Prediction) error {
			prediction.Resolved = true
			prediction.WinningOutcomeId = winningOutcomeId
			return nil
		},
		func(prediction *models.Prediction) map[string]float64 {
			winnings := map[string]float64{}
			outcomePools := prediction.OutcomePools()
			for userId, bet := range prediction.Bets {
				if bet.OutcomeId == winningOutcomeId {
					winnings[userId] = bet.Wager + prediction.PossibleGain(bet, outcomePools)
				}
			}
			return winnings
		})
}

// Cancel the prediction and refund all wagers. Returns the refunds indexed by user ID.
func CancelPrediction(
	serverId string,
	predictionId models.JacuzziId,
) (*models.Prediction, map[string]PredictionPayout, error) {
	return endPrediction(serverId, predictionId,
		func(prediction *models.Prediction) error {
			prediction.ManuallyCancelled = true
			return nil
		},
		getAllWagers)
}

// Refund all wagers on a prediction that has expired. Fails if it hasn't expired, or has already ended another way.
// Returns the refunds indexed by user ID.
func RefundExpiredPrediction(
	serverId string,
	predictionId models.JacuzziId,
	now time.Time,
) (*models.Prediction, map[string]PredictionPayout, error) {
	return endPrediction(serverId, predictionId,
		func(prediction *models.Prediction) error {
			if now.Before(prediction.ExpirationTime) {
				return fmt.Errorf("Prediction %d hasn't expired yet.", prediction.Id)
			}
			return nil
		},
		getAllWagers)
}
