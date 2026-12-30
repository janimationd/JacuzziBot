package db

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/janimationd/JacuzziBot/models"
	bolt "go.etcd.io/bbolt"
)

// Run a read-only transaction on the server's database. The same warning as updateServer applies.
func viewServer(serverId string, fn func(tx *bolt.Tx) error) error {
	db, err := getDb(serverId)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.View(fn)
}

// Run a transaction on the server's database. If fn returns an error, none of its changes are saved.
// You MUST NOT start another transaction on the same server inside of fn, or the program WILL deadlock.
func updateServer(serverId string, fn func(tx *bolt.Tx) error) error {
	db, err := getDb(serverId)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.Update(fn)
}

// A bucket whose values are all records of type T, stored as JSON.
type table[T any] struct {
	bucketName string
	// What to call one of the records in messages, e.g. "Tama".
	noun string
}

// Get the record with the given key. Returns nil if it doesn't exist.
func (t table[T]) get(tx *bolt.Tx, key []byte) (*T, error) {
	bucket := tx.Bucket([]byte(t.bucketName))
	if bucket == nil {
		return nil, nil
	}
	recordBytes := bucket.Get(key)
	if recordBytes == nil {
		return nil, nil
	}
	return t.decode(recordBytes)
}

// Always decodes into a new record, because unmarshalling into an existing one would merge their maps.
func (t table[T]) decode(recordBytes []byte) (*T, error) {
	record := new(T)
	if err := json.Unmarshal(recordBytes, record); err != nil {
		return nil, fmt.Errorf("Couldn't unmarshall %s: %w", t.noun, err)
	}
	return record, nil
}

// Create or overwrite the record with the given key.
func (t table[T]) put(tx *bolt.Tx, key []byte, record *T) error {
	bucket, err := tx.CreateBucketIfNotExists([]byte(t.bucketName))
	if err != nil {
		return err
	}
	recordBytes, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("Couldn't marshall %s: %w", t.noun, err)
	}
	return bucket.Put(key, recordBytes)
}

// Call fn on every record. If a record is invalid then fn gets the error instead of the record, so that it can decide
// whether to skip it (by returning nil) or stop. fn is allowed to modify the table.
func (t table[T]) forEach(tx *bolt.Tx, fn func(key []byte, record *T, err error) error) error {
	bucket := tx.Bucket([]byte(t.bucketName))
	if bucket == nil {
		return nil
	}
	keys, err := copyBucketKeys(bucket)
	if err != nil {
		return err
	}
	for _, key := range keys {
		// It might've been deleted by an earlier call to fn.
		recordBytes := bucket.Get(key)
		if recordBytes == nil {
			continue
		}
		record, err := t.decode(recordBytes)
		if err = fn(key, record, err); err != nil {
			return err
		}
	}
	return nil
}

// Get the record with the given ID. Returns a descriptive error if it doesn't exist.
func (t table[T]) getById(tx *bolt.Tx, id models.JacuzziId) (*T, error) {
	record, err := t.get(tx, models.BytesFromJacuzziId(id))
	if err == nil && record == nil {
		err = fmt.Errorf("%s %d doesn't exist.", t.noun, id)
	}
	return record, err
}

// Load the record with the given ID, change it with fn, and save it. Returns the new record. If this returns an error,
// the caller must return it from the transaction so that nothing is saved.
func (t table[T]) modifyByIdInTx(tx *bolt.Tx, id models.JacuzziId, fn func(record *T) error) (*T, error) {
	record, err := t.getById(tx, id)
	if err != nil {
		return nil, err
	}
	if err = fn(record); err != nil {
		return nil, err
	}
	if err = t.put(tx, models.BytesFromJacuzziId(id), record); err != nil {
		return nil, err
	}
	return record, nil
}

// Like modifyByIdInTx, but in a transaction of its own.
func (t table[T]) modifyById(serverId string, id models.JacuzziId, fn func(record *T) error) (*T, error) {
	var record *T
	err := updateServer(serverId, func(tx *bolt.Tx) error {
		var err error
		record, err = t.modifyByIdInTx(tx, id, fn)
		return err
	})
	if err != nil {
		log.Printf("Couldn't modify %s %d: %s\n", t.noun, id, err.Error())
		return nil, err
	}
	return record, nil
}
