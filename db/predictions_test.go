package db

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/janimationd/JacuzziBot/models"
)

const testPredictionId = models.JacuzziId(7)

// Create a prediction where "a" has bet 15 on A and "b" has bet 30 on B, out of 100 points each.
func setUpPrediction(t *testing.T) {
	t.Helper()
	useTempDb(t)
	err := StorePrediction(testServerId, &models.Prediction{
		Id: testPredictionId, Outcomes: []string{"first", "second"}, Bets: map[string]models.PredictionBet{},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, userId := range []string{"a", "b"} {
		if _, err := ModifyUserPoints(testServerId, userId, 100); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := RaiseBetOnPrediction(testServerId, testPredictionId, "a", 5); err == nil {
		t.Error("Raising a bet that wasn't placed should fail")
	}
	if _, _, err := PlaceBetOnPrediction(testServerId, testPredictionId, "a", models.PredictionBet{OutcomeId: 'A', Wager: 10}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := PlaceBetOnPrediction(testServerId, testPredictionId, "a", models.PredictionBet{OutcomeId: 'B', Wager: 1}); err == nil {
		t.Error("Betting twice should fail")
	}
	if _, _, err := RaiseBetOnPrediction(testServerId, testPredictionId, "a", 500); err == nil {
		t.Error("Betting more than they have should fail")
	}
	if _, user, err := RaiseBetOnPrediction(testServerId, testPredictionId, "a", 5); err != nil || user.Points != 85 {
		t.Fatalf("Got %+v, %v, want 85 points left", user, err)
	}
	if _, _, err := PlaceBetOnPrediction(testServerId, testPredictionId, "b", models.PredictionBet{OutcomeId: 'B', Wager: 30}); err != nil {
		t.Fatal(err)
	}
	// None of the failed bets cost anything
	checkUser(t, models.User{UserId: "a", Points: 85})
	checkUser(t, models.User{UserId: "b", Points: 70})
}

func TestMissingPrediction(t *testing.T) {
	useTempDb(t)
	if _, err := ModifyUserPoints(testServerId, "user", 10); err != nil {
		t.Fatal(err)
	}
	_, getErr := GetPrediction(testServerId, 1)
	_, _, placeErr := PlaceBetOnPrediction(testServerId, 1, "user", models.PredictionBet{Wager: 1})
	_, _, raiseErr := RaiseBetOnPrediction(testServerId, 1, "user", 1)
	_, _, resolveErr := ResolvePrediction(testServerId, 1, 'A')
	_, _, cancelErr := CancelPrediction(testServerId, 1)
	for i, err := range []error{getErr, placeErr, raiseErr, resolveErr, cancelErr} {
		if err == nil {
			t.Errorf("Operation %d should fail on a missing prediction", i)
		}
	}
	checkUser(t, models.User{UserId: "user", Points: 10})
}

func TestResolvePrediction(t *testing.T) {
	setUpPrediction(t)

	// If several admins resolve it at once, it must only pay out once.
	var successes atomic.Int32
	var waitGroup sync.WaitGroup
	for range 4 {
		waitGroup.Go(func() {
			_, payouts, err := ResolvePrediction(testServerId, testPredictionId, 'A')
			if err == nil {
				successes.Add(1)
				if len(payouts) != 1 || payouts["a"].Amount != 30 || payouts["a"].User.Points != 115 {
					t.Errorf("Payouts = %+v, want 30 points to a", payouts)
				}
			}
		})
	}
	waitGroup.Wait()
	if successes.Load() != 1 {
		t.Errorf("Resolved %d times, want 1", successes.Load())
	}

	if _, _, err := CancelPrediction(testServerId, testPredictionId); err == nil {
		t.Error("Cancelling a resolved prediction should fail")
	}
	if _, _, err := RaiseBetOnPrediction(testServerId, testPredictionId, "a", 1); err == nil {
		t.Error("Raising a bet on a resolved prediction should fail")
	}
	checkUser(t, models.User{UserId: "a", Points: 115})
	checkUser(t, models.User{UserId: "b", Points: 70})
	stored, err := GetPrediction(testServerId, testPredictionId)
	if err != nil || !stored.Resolved || stored.WinningOutcomeId != 'A' || stored.Bets["a"].Wager != 15 {
		t.Errorf("Stored prediction = %+v, %v", stored, err)
	}
}

func TestCancelPrediction(t *testing.T) {
	setUpPrediction(t)
	_, refunds, err := CancelPrediction(testServerId, testPredictionId)
	if err != nil || len(refunds) != 2 || refunds["a"].Amount != 15 || refunds["b"].Amount != 30 {
		t.Errorf("Refunds = %+v, %v, want 15 to a and 30 to b", refunds, err)
	}
	if _, _, err := CancelPrediction(testServerId, testPredictionId); err == nil {
		t.Error("Cancelling twice should fail")
	}
	checkUser(t, models.User{UserId: "a", Points: 100})
	checkUser(t, models.User{UserId: "b", Points: 100})
}
