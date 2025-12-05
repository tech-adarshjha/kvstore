package kvstore

import (
	"github.com/dgraph-io/badger/v3"
)

// DatabaseType is an underlying database. Available types: Badger
type DatabaseType int

const (
	Badger DatabaseType = iota // BadgerDB datsbase type.
)

// Options is used to configure options when opening the storage.
type Options struct {
	// Name is the database name. [Required]
	// The database will stored under "Path/Name"
	Name string

	// Path is the directory where the Store is stored. By default stores in the home directory "Home Directory/Name".
	Path string

	// BadgerOptions is used to set the options for the underlying badger database.
	BadgerOptions *badger.Options
}
