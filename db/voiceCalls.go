package db

import (
	"log"

	bolt "go.etcd.io/bbolt"

	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
)

var voiceCallTable = table[models.VoiceCall]{bucketName: "VoiceCalls", noun: "voice call"}

// Get the voice call in the channel. Returns an empty voice call if we don't know of one.
func getVoiceCallOrEmpty(tx *bolt.Tx, channelId string) (*models.VoiceCall, error) {
	voiceCall, err := voiceCallTable.get(tx, []byte(channelId))
	if err == nil && voiceCall == nil {
		voiceCall = &models.VoiceCall{ChannelId: channelId, Users: utils.NewSet[string]()}
	}
	return voiceCall, err
}

func GetVoiceCall(serverId string, channelId string) (models.VoiceCall, error) {
	var voiceCall *models.VoiceCall
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		var err error
		voiceCall, err = getVoiceCallOrEmpty(tx, channelId)
		return err
	})
	if err != nil {
		log.Println("Couldn't fetch voice call:", err)
		return models.VoiceCall{}, err
	}
	return *voiceCall, nil
}

func ModifyVoiceCallUsers(serverId string, channelId string, op Operation, userId string) (models.VoiceCall, error) {
	var voiceCall *models.VoiceCall

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		voiceCall, err = getVoiceCallOrEmpty(tx, channelId)
		if err != nil {
			return err
		}
		switch op {
		case Add:
			if !voiceCall.Users.Add(userId) {
				log.Printf("Voice call for channel %s already had user %s in it; didn't add.\n", channelId, userId)
			}
		case Remove:
			if !voiceCall.Users.Remove(userId) {
				log.Printf("Voice call for channel %s didn't have user %s in it; didn't remove.\n", channelId, userId)
			}
		}
		return voiceCallTable.put(tx, []byte(channelId), voiceCall)
	})

	if err != nil {
		log.Println("Couldn't create or update voice call record:", err)
		return models.VoiceCall{}, err
	}
	return *voiceCall, nil
}

// Get all voice calls that satisfy the filter.
func filterVoiceCalls(serverId string, filter func(*models.VoiceCall) bool) ([]models.VoiceCall, error) {
	var voiceCalls []models.VoiceCall
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		return voiceCallTable.forEach(tx, func(_ []byte, voiceCall *models.VoiceCall, err error) error {
			if err != nil {
				return err
			}
			if filter(voiceCall) {
				voiceCalls = append(voiceCalls, *voiceCall)
			}
			return nil
		})
	})
	return voiceCalls, err
}

// Get the voice call that the user is in. Returns a blank voice call if they aren't in one.
func GetVoiceCallForUser(serverId string, userId string) (models.VoiceCall, error) {
	voiceCalls, err := filterVoiceCalls(serverId, func(voiceCall *models.VoiceCall) bool {
		return voiceCall.ContainsUser(userId)
	})
	if err != nil || len(voiceCalls) == 0 {
		return models.VoiceCall{}, err
	}
	return voiceCalls[len(voiceCalls)-1], nil
}

// Get all active voice calls that have at least one user in them right now.
func GetAllVoiceCallsWithParticipants(serverId string) ([]models.VoiceCall, error) {
	return filterVoiceCalls(serverId, func(voiceCall *models.VoiceCall) bool {
		return voiceCall.Users.Size() != 0
	})
}
