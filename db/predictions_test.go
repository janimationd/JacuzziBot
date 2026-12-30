package db

import (
	"testing"

	"github.com/janimationd/JacuzziBot/models"
)

func TestPredictions(t *testing.T) {
	useTempDb(t)
	const id = models.JacuzziId(7)

	// Nothing works on a prediction that doesn't exist, whether or not any others do.
	checkMissing := func(id models.JacuzziId) {
		t.Helper()
		if _, err := GetPrediction(testServerId, id); err == nil {
			t.Error("GetPrediction should fail")
		}
		if _, err := PlaceBetOnPrediction(testServerId, id, "user", models.PredictionBet{Wager: 1}); err == nil {
			t.Error("PlaceBetOnPrediction should fail")
		}
		if _, err := RaiseBetOnPrediction(testServerId, id, "user", 1); err == nil {
			t.Error("RaiseBetOnPrediction should fail")
		}
		if _, err := ResolvePrediction(testServerId, id, 'A'); err == nil {
			t.Error("ResolvePrediction should fail")
		}
		if _, err := CancelPrediction(testServerId, id); err == nil {
			t.Error("CancelPrediction should fail")
		}
	}
	checkMissing(id)
	err := StorePrediction(testServerId, &models.Prediction{Id: id, Bets: map[string]models.PredictionBet{}})
	if err != nil {
		t.Fatal(err)
	}
	checkMissing(id + 1)

	if _, err := RaiseBetOnPrediction(testServerId, id, "user", 5); err == nil {
		t.Error("Raising a bet that wasn't placed should fail")
	}
	bet := models.PredictionBet{OutcomeId: 'A', Wager: 10}
	if _, err := PlaceBetOnPrediction(testServerId, id, "user", bet); err != nil {
		t.Fatal(err)
	}
	if _, err := PlaceBetOnPrediction(testServerId, id, "user", models.PredictionBet{OutcomeId: 'B', Wager: 1}); err == nil {
		t.Error("Betting twice should fail")
	}
	if _, err := RaiseBetOnPrediction(testServerId, id, "user", 5); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolvePrediction(testServerId, id, 'A'); err != nil {
		t.Fatal(err)
	}
	returned, err := CancelPrediction(testServerId, id)
	if err != nil {
		t.Fatal(err)
	}

	stored, err := GetPrediction(testServerId, id)
	if err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]*models.Prediction{"returned": returned, "stored": stored} {
		if got := p.Bets["user"]; got.OutcomeId != 'A' || got.Wager != 15 {
			t.Errorf("%s bet = %+v, want 15 on A", name, got)
		}
		if !p.Resolved || p.WinningOutcomeId != 'A' || !p.ManuallyCancelled {
			t.Errorf("%s prediction wasn't resolved and cancelled: %+v", name, p)
		}
	}
}
