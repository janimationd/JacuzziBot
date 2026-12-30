package db

import "testing"

func TestVoiceCalls(t *testing.T) {
	useTempDb(t)
	checkActive := func(want int) {
		t.Helper()
		calls, err := GetAllVoiceCallsWithParticipants(testServerId)
		if err != nil || len(calls) != want {
			t.Errorf("Got %d active calls, %v, want %d", len(calls), err, want)
		}
	}
	checkUserIn := func(userId string, want string) {
		t.Helper()
		call, err := GetVoiceCallForUser(testServerId, userId)
		if err != nil || call.ChannelId != want {
			t.Errorf("User %s is in %q, %v, want %q", userId, call.ChannelId, err, want)
		}
	}
	modify := func(channelId string, op Operation, userId string) {
		t.Helper()
		if _, err := ModifyVoiceCallUsers(testServerId, channelId, op, userId); err != nil {
			t.Error(err)
		}
	}

	checkActive(0)
	checkUserIn("a", "")
	// Removing someone from an unknown call isn't an error.
	modify("one", Remove, "a")
	checkActive(0)

	call, err := GetVoiceCall(testServerId, "empty")
	if err != nil || call.ChannelId != "empty" || call.Users.Size() != 0 {
		t.Errorf("Got %+v, %v, want a new empty call", call, err)
	}
	checkActive(0)

	modify("one", Add, "a")
	modify("one", Add, "a")
	modify("one", Add, "b")
	modify("two", Add, "c")
	checkActive(2)
	checkUserIn("b", "one")
	checkUserIn("c", "two")

	modify("one", Remove, "a")
	modify("one", Remove, "a")
	checkUserIn("a", "")
	modify("one", Remove, "b")
	checkActive(1)
}

func TestClaimNextJacuzziId(t *testing.T) {
	useTempDb(t)
	for want := uint64(1); want <= 3; want++ {
		if got, err := ClaimNextJacuzziId(testServerId); err != nil || got != want {
			t.Errorf("Got ID %d, %v, want %d", got, err, want)
		}
	}
}
