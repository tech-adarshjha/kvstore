// Package kvstore is a wrapper for key value storage.
//
// Currently the backend database used is BadgerDB.
package kvstore

import (
	"sync"
)

var storeMap map[string]Store = make(map[string]Store)
var storeMapLock sync.Mutex

// Item is an interface for performing CRUD operations on item (key,value) in the store.
type Item interface {
	// GetValue returns the current cached value.
	GetValue() []byte
	// GetKey returns the key.
	GetKey() []byte

	// Create creates the item in the store.
	// If the key already exists, returns an error.
	// Use Upsert to avoid an error.
	Create() error

	// Upsert creates a new item or updates an existing item in the store.
	Upsert() error

	// Update updates an exisiting item in the store with newValue.
	// If the key does not exists, returns an error.
	Update(newValue []byte) error

	// Delete removes an existing item from the store.
	// If the key does not exist, nothing happens.
	Delete() error
}

// Store is an interface for perfoming operations on the store.
type Store interface {
	// GetItem returns the item of a given key from the store.
	// Returns nil the if the item doesn't exist.
	// key must not be empty or nil.
	GetItem(key []byte) (Item, error)

	// DeleteItem removes an item with a given key from the store.
	// If the key does not exist, nothing happens.
	DeleteItem(key []byte) error

	// Item returns a local cached item with key and value.
	// Does not run any CRUD operations on the store. (See the Item interface for CRUD operations)
	// key must not be empty or nil.
	Item(key []byte, value []byte) Item

	// Exists returns true if the store exists in the file-system.
	Exists() (bool, error)

	// Drop closes the store (if open) and deletes it.
	// CRUD operations executed after the store is dropped will create a new store.
	Drop() error

	// Move moves the store from current path to the new path.
	// If the new path doesn't exist tries to create it.
	// Pending CRUD operations will unblock after Move() completes.
	Move(newPath string) error

	// Copy extracts a backup and imports it to the new store.
	// If the new path doesn't exist tries to create it.
	// Unlike Drop() or Move(), CRUD operations are not blocked.
	// Returns an error if a copy is already in progress to the same destination path.
	Copy(newPath string) error

	// Close closes the store after all "running" operations are complete.
	// Operations executed after the store is closed will try and re-open the store.
	// Does nothing if already closed.
	// Returns the underlying error if the underlying database failed to close in a clean manner. (The store will still be closed).
	// Using Close() before closing the process is recommended, but optional.
	Close() error
}

// New creates a Store instance.
// Afterwards "Open" should be called.
func New(options Options) (Store, error) {
	storeMapLock.Lock()
	defer storeMapLock.Unlock()

	if store, ok := storeMap[options.Path+"/"+options.Name]; ok {
		return store, nil
	}

	store, err := newBadger(options)
	if err != nil {
		return nil, err
	}

	storeMap[options.Path+"/"+options.Name] = store

	return store, nil
}
