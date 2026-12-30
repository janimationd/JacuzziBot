package db

import (
	"log"

	"github.com/janimationd/JacuzziBot/models"
	bolt "go.etcd.io/bbolt"
)

// This database keeps track of the next incrementally increasing JacuzziId that's available.
// We purposefully don't track a database of all IDs mapped to what they were claimed by.

const nextIdBucketName string = "NextJacuzziId"
const nextIdKey string = "next"

// Claim the next available JacuzziId as part of a larger transaction.
func claimNextJacuzziIdInTx(tx *bolt.Tx) (models.JacuzziId, error) {
	nextId := models.JacuzziId(1)

	bucket, err := tx.CreateBucketIfNotExists([]byte(nextIdBucketName))
	if err != nil {
		return models.NoId, err
	}
	if nextIdBytes := bucket.Get([]byte(nextIdKey)); nextIdBytes != nil {
		nextId = models.JacuzziIdFromBytes(nextIdBytes)
	}
	return nextId, bucket.Put([]byte(nextIdKey), models.BytesFromJacuzziId(nextId+1))
}

// Claim the next available JacuzziId. Internally increments the next available value.
func ClaimNextJacuzziId(serverId string) (models.JacuzziId, error) {
	var nextId models.JacuzziId

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		nextId, err = claimNextJacuzziIdInTx(tx)
		return err
	})

	if err != nil {
		log.Println("Couldn't claim the next JacuzziId:", err)
		return models.NoId, err
	}
	log.Printf("JacuzziId %d claimed!\n", nextId)
	return nextId, nil
}
