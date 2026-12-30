package db

import (
	"fmt"
	"log"
	"time"

	"github.com/janimationd/JacuzziBot/constants"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	bolt "go.etcd.io/bbolt"
)

const tamaChannelBucketName string = "TamaChannel"
const tamaMinigameRoleBucketName string = "TamaMinigameRole"

var tamaTable = table[models.Tama]{bucketName: "Tamas", noun: "Tama"}
var tamaTransferTable = table[models.TamaTransfer]{bucketName: "TamaTransfers", noun: "Tama transfer"}

// All Tama bucket names should be listed here:
var tamaBucketNames = []string{
	tamaTable.bucketName, tamaChannelBucketName, tamaMinigameRoleBucketName, tamaTransferTable.bucketName,
}

// Get a setting which is stored in its own bucket, with a key that's the same as the bucket's name. Returns "" if it
// isn't set.
func getSetting(tx *bolt.Tx, bucketName string) string {
	bucket := tx.Bucket([]byte(bucketName))
	if bucket == nil {
		return ""
	}
	return string(bucket.Get([]byte(bucketName)))
}

// Like getSetting, but logs any problems.
func loadSetting(serverId string, bucketName string) string {
	var value string
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		value = getSetting(tx, bucketName)
		return nil
	})
	if err != nil {
		log.Printf("Could not fetch %s: %s\n", bucketName, err.Error())
	} else if value == "" {
		log.Printf("%s isn't registered yet.\n", bucketName)
	}
	return value
}

// Store a setting that can only be set once. If it's already set, returns an error made from alreadySetFormat and the
// existing value.
func registerSetting(serverId string, bucketName string, value string, alreadySetFormat string) error {
	err := updateServer(serverId, func(tx *bolt.Tx) error {
		if existing := getSetting(tx, bucketName); existing != "" {
			return fmt.Errorf(alreadySetFormat, existing)
		}
		bucket, err := tx.CreateBucketIfNotExists([]byte(bucketName))
		if err != nil {
			return err
		}
		return bucket.Put([]byte(bucketName), []byte(value))
	})
	if err != nil {
		log.Printf("Could not register %s: %s\n", bucketName, err.Error())
	}
	return err
}

func RegisterTamaChannel(serverId string, channelId string) error {
	return registerSetting(serverId, tamaChannelBucketName, channelId,
		"Channel <#%s> is already registered as a Tama minigame.")
}

func GetTamaChannel(serverId string) string {
	return loadSetting(serverId, tamaChannelBucketName)
}

func RegisterTamaMinigameRole(serverId string, minigameRoleId string) error {
	return registerSetting(serverId, tamaMinigameRoleBucketName, minigameRoleId,
		"Minigame role <@%s> already exists.")
}

func GetTamaMinigameRole(serverId string) string {
	return loadSetting(serverId, tamaMinigameRoleBucketName)
}

// If the Tama already exists, overwrites it. channelId is the channel the request originated from; if it isn't the
// registered channel on this server then the request fails.
func StoreTama(serverId string, channelId string, tama *models.Tama) error {
	err := updateServer(serverId, func(tx *bolt.Tx) error {
		registeredChannelId := getSetting(tx, tamaChannelBucketName)
		if registeredChannelId == "" {
			return fmt.Errorf("No channel is registered as a Tama minigame yet.")
		}
		if registeredChannelId != channelId {
			return fmt.Errorf("Tama must be created in the registered channel <#%s>.", registeredChannelId)
		}
		return tamaTable.put(tx, models.BytesFromJacuzziId(tama.Id), tama)
	})
	if err != nil {
		log.Println("Couldn't store Tama:", err)
	}
	return err
}

// Get the Tama from the database. Returns a descriptive error if the Tama doesn't exist.
func GetTama(serverId string, tamaId models.JacuzziId) (*models.Tama, error) {
	var tama *models.Tama
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		var err error
		tama, err = tamaTable.getById(tx, tamaId)
		return err
	})
	if err != nil {
		log.Println("Couldn't get Tama:", err)
	}
	return tama, err
}

// Get a map of all Tamas, optionally filtered by:
// - userId: if not "", filter to those owned by the given user
// - aliveOnly: if true, only return alive Tamas
// - hatchedOnly: if true, only return hatched Tamas (not eggs)
func GetAllTamas(serverId string, userId string, aliveOnly bool, hatchedOnly bool) (map[models.JacuzziId]*models.Tama, error) {
	tamas := make(map[models.JacuzziId]*models.Tama)

	err := viewServer(serverId, func(tx *bolt.Tx) error {
		return tamaTable.forEach(tx, func(key []byte, tama *models.Tama, err error) error {
			tamaId := models.JacuzziIdFromBytes(key)
			if err != nil {
				log.Printf("Skipping invalid Tama %d: %s\n", tamaId, err.Error())
				return nil
			}

			// Check filters
			satisfiesOwningUserFilter := userId == "" || tama.Owner == userId
			satisfiesAliveFilter := !aliveOnly || tama.IsAlive()
			satisfiesHatchedFilter := !hatchedOnly || tama.HasHatched()
			if satisfiesOwningUserFilter && satisfiesAliveFilter && satisfiesHatchedFilter {
				tamas[tamaId] = tama
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return tamas, nil
}

// If replaceOwner is false, will return an error when the Tama is already owned by someone.
func ChangeTamaOwner(
	serverId string,
	tamaId models.JacuzziId,
	newOwnerId string,
	replaceOwner bool,
) (*models.Tama, error) {
	return tamaTable.modifyById(serverId, tamaId, func(tama *models.Tama) error {
		if tama.IsOwned() && !replaceOwner {
			return fmt.Errorf("Tama is already owned by <@%s>, cannot overwrite", tama.Owner)
		}
		tama.Owner = newOwnerId
		return nil
	})
}

// Name the Tama. Returns an error if another Tama already has the same name.
func NameTama(serverId string, tamaId models.JacuzziId, newName string) (*models.Tama, error) {
	var tama *models.Tama

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		tama, err = tamaTable.getById(tx, tamaId)
		if err != nil {
			return err
		}

		// Ensure the uniqueness of the name across all Tamas.
		err = tamaTable.forEach(tx, func(key []byte, otherTama *models.Tama, err error) error {
			otherId := models.JacuzziIdFromBytes(key)
			// Ignore errors
			if err == nil && otherId != tamaId && otherTama.Name == newName {
				return fmt.Errorf("Name already in use on Tama %d.", otherId)
			}
			return nil
		})
		if err != nil {
			return err
		}

		tama.Name = newName
		return tamaTable.put(tx, models.BytesFromJacuzziId(tamaId), tama)
	})

	if err != nil {
		log.Println("Couldn't name Tama:", err)
		return nil, err
	}
	return tama, nil
}

// Care for the Tama.
// If its mood is updated, returns the change as the second return value.
// If it is an egg, this might cause it to hatch, in which case we return true for the third return value.
func CareForTama(
	serverId string,
	tamaId models.JacuzziId,
	userTimezone *time.Location,
) (*models.Tama, models.ModifyMoodResult, bool, error) {
	hatched := false
	result := models.ModifyMoodResult{}

	tama, err := tamaTable.modifyById(serverId, tamaId, func(tama *models.Tama) error {
		if tama.IsDead() {
			return fmt.Errorf("Tama %s is dead, and can no longer be cared for.", tama.GetNameAndId())
		}

		nextCareTime := tama.GetNextCareTime()
		if time.Now().Before(nextCareTime) {
			return fmt.Errorf(
				"This action is still cooling down.\n\nYou will be able to perform it again at `%s` (in %s).",
				utils.FormatUITime(nextCareTime.In(userTimezone)),
				utils.FormatUIDuration(time.Until(nextCareTime)))
		}

		tama.LastCareTime = time.Now().Unix()
		if tama.IsEgg() {
			tama.EggCareCount++
			// Time to hatch!
			if tama.EggCareCount >= constants.EggCareHatchThreshold {
				tama.Hatch()
				hatched = true
			}
		} else {
			result = tama.ModifyMood(1)
		}
		return nil
	})

	if err != nil {
		return nil, result, false, err
	}
	return tama, result, hatched, nil
}

// Feed the Tama one food. Assumes you've already sold food to the Tama's owner successfully.
func FeedTama(serverId string, tamaId models.JacuzziId, ownerTimezone *time.Location) (*models.Tama, error) {
	return tamaTable.modifyById(serverId, tamaId, func(tama *models.Tama) error {
		if tama.IsDead() {
			return fmt.Errorf("Tama %s is dead, and can no longer be fed.", tama.GetNameAndId())
		}
		if tama.Hunger(ownerTimezone) == 0 {
			return fmt.Errorf("This Tama is already full. You don't need to feed it again until tomorrow (your local time).")
		}
		// Reduce its hunger
		tama.Feed(ownerTimezone)
		return nil
	})
}

type DeleteTamaResult struct {
	// The updated state of the tama that was in love with the one that was deleted.
	LoveTarget *models.Tama
}

// Delete the given Tama from the DB. This is permanent!
func DeleteTama(serverId string, tamaId models.JacuzziId) (DeleteTamaResult, error) {
	result := DeleteTamaResult{}

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(tamaTable.bucketName))
		if bucket == nil {
			return fmt.Errorf("Couldn't delete Tama because Tamas bucket doesn't exist.")
		}
		err := bucket.Delete(models.BytesFromJacuzziId(tamaId))
		if err != nil {
			return err
		}

		// For each other remaining Tama:
		// 1. Remove relationship score entries towards the deleted Tama
		// 2. If it was in love with the deleted Tama, damage its mood (but don't kill it).
		return tamaTable.forEach(tx, func(key []byte, otherTama *models.Tama, err error) error {
			if err != nil {
				return fmt.Errorf("Failed to process Tama %d during deletion: %w", models.JacuzziIdFromBytes(key), err)
			}

			// The Tama in love with this one takes mood damage
			if otherTama.LoveTarget == tamaId {
				result.LoveTarget = otherTama
				otherTama.Mood = max(otherTama.Mood-constants.TamaSaleLoveTargetMoodDamage, -models.TamaMoodLimit+1)
				otherTama.LoveTarget = models.NoId
			}

			// Delete the other tama's relationship entry towards this one
			delete(otherTama.Relationships, tamaId)
			return tamaTable.put(tx, key, otherTama)
		})
	})

	if err != nil {
		log.Printf("Couldn't delete Tama: %s\n", err.Error())
	}
	return result, err
}

// Create a pending transfer. Returns an error if the Tama already has one.
func CreateTamaTransfer(
	serverId string,
	tamaId models.JacuzziId,
	oldOwnerId string,
	newOwnerId string,
) (*models.TamaTransfer, error) {
	transfer := &models.TamaTransfer{
		TamaId:     tamaId,
		OldOwnerId: oldOwnerId,
		NewOwnerId: newOwnerId,
	}

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		existing, err := tamaTransferTable.get(tx, models.BytesFromJacuzziId(tamaId))
		if err != nil {
			return err
		}
		if existing != nil {
			return fmt.Errorf("A pending transfer for Tama #%d already exists: <@%s> -> <@%s>. "+
				"You'll have to cancel it before making a new one.",
				tamaId, existing.OldOwnerId, existing.NewOwnerId)
		}
		return tamaTransferTable.put(tx, models.BytesFromJacuzziId(tamaId), transfer)
	})

	if err != nil {
		return nil, fmt.Errorf("Couldn't create Tama transfer: %w", err)
	}
	return transfer, nil
}

// Get the pending transfer for the Tama. Returns nil if there isn't one.
func GetTamaTransfer(serverId string, tamaId models.JacuzziId) (*models.TamaTransfer, error) {
	var transfer *models.TamaTransfer
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		var err error
		transfer, err = tamaTransferTable.get(tx, models.BytesFromJacuzziId(tamaId))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("Couldn't get Tama transfer: %w", err)
	}
	return transfer, nil
}

func DeleteTamaTransfer(serverId string, tamaId models.JacuzziId) error {
	return updateServer(serverId, func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(tamaTransferTable.bucketName))
		if bucket == nil {
			return fmt.Errorf("%s bucket doesn't exist on delete%s",
				tamaTransferTable.bucketName, constants.ErrorReportMessageSuffix)
		}
		return bucket.Delete(models.BytesFromJacuzziId(tamaId))
	})
}

func BackupTamaBuckets(serverId string) (string, error) {
	return backupBuckets(serverId, tamaBucketNames)
}

func WipeTamaBuckets(serverId string) error {
	return wipeBuckets(serverId, tamaBucketNames)
}

func RestoreTamaBucketsFromBackup(serverId string, backupTime string) error {
	return restoreBucketsFromBackup(serverId, backupTime, tamaBucketNames)
}
