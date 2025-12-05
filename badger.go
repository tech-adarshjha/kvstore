package kvstore

import (
	"errors"
	"io"
	"log"
	"os"
	"sync"

	"github.com/dgraph-io/badger/v3"
	"github.com/otiai10/copy"
)

type badgerDatabase struct {
	db     *badger.DB
	dbLock sync.Mutex // database lock to prevent race conditions.
	path   string
	name   string

	options badger.Options

	copyMap     map[string]bool // use to prevent an edge-case where trying to copy to the same database.
	copyMapLock sync.Mutex

	operationCount sync.WaitGroup // counts the number of "active operations"
}

type setMode int

const (
	setModeCreate setMode = iota
	setModeUpdate
	setModeUpsert
)

func newBadger(options Options) (Store, error) {
	if len(options.Name) == 0 {
		return nil, errors.New("name is required in options")
	}

	var err error
	path := options.Path

	if len(path) == 0 {
		path, err = os.UserHomeDir()
		if err != nil {
			log.Fatal(err)
		}
	}

	dbpath := path + "/" + options.Name
	badgerOptions := badger.DefaultOptions(dbpath)
	if options.BadgerOptions != nil {
		badgerOptions = *options.BadgerOptions
		badgerOptions.Dir = dbpath
	}

	return &badgerDatabase{
		path:    path,
		name:    options.Name,
		options: badgerOptions,
		copyMap: map[string]bool{},
	}, nil
}

func (d *badgerDatabase) getDatabasePath() string {
	return d.path + "/" + d.name
}

func (d *badgerDatabase) open() error {
	if d.db != nil {
		// Already open.
		return nil
	}

	var err error
	d.db, err = badger.Open(d.options)
	if err != nil {
		return nil
	}

	return nil
}

func (d *badgerDatabase) acquire() error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()

	if err := d.open(); err != nil {
		return err
	}

	d.operationCount.Add(1)
	return nil
}

func (d *badgerDatabase) release() {
	d.operationCount.Done()
}

func (d *badgerDatabase) Item(key []byte, value []byte) Item {
	return &badgerItem{
		key:   key,
		value: value,
		db:    d,
	}
}

func (d *badgerDatabase) GetItem(key []byte) (Item, error) {
	if len(key) == 0 {
		return nil, &EmptyKeyError{}
	}

	if err := d.acquire(); err != nil {
		return nil, err
	}
	defer d.release()

	var value []byte

	if err := d.db.View(func(txn *badger.Txn) error {
		badgerItem, rerr := txn.Get(key)
		if rerr != nil {
			return rerr
		}

		value, rerr = badgerItem.ValueCopy(nil)
		if rerr != nil {
			return rerr
		}
		return nil
	}); err != nil {
		if errors.Is(err, badger.ErrKeyNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &badgerItem{
		key:   key,
		value: value,
		db:    d,
	}, nil
}

func (d *badgerDatabase) DeleteItem(key []byte) error {
	item := &badgerItem{
		key:   key,
		value: nil,
		db:    d,
	}

	return item.Delete()
}

func (d *badgerDatabase) set(key []byte, value []byte, mode setMode) error {
	if len(key) == 0 {
		return &EmptyKeyError{}
	}

	if value == nil {
		value = []byte{}
	}

	if err := d.acquire(); err != nil {
		return err
	}
	defer d.release()

	if err := d.db.Update(func(txn *badger.Txn) error {
		if mode != setModeUpsert {
			_, rerr := txn.Get(key)

			if rerr == nil && mode == setModeCreate {
				// Already created.
				return &KeyAlreadyExistsError{}
			}

			if rerr != nil && errors.Is(rerr, badger.ErrKeyNotFound) && mode == setModeUpdate {
				return &KeyNotFoundError{}
			}
		}
		return txn.Set(key, value)
	}); err != nil {
		if errors.Is(err, badger.ErrConflict) {
			return &TransactionConflictError{}
		}
		return err
	}

	return nil
}

func (d *badgerDatabase) delete(key []byte) error {
	if len(key) == 0 {
		return &EmptyKeyError{}
	}

	if err := d.acquire(); err != nil {
		return err
	}
	defer d.release()

	return d.db.Update(func(txn *badger.Txn) error {
		return txn.Delete(key)
	})
}

func (d *badgerDatabase) close() error {
	if d.db == nil {
		// Already closed.
		return nil
	}

	// Wait until all "running" operations to complete.
	d.operationCount.Wait()

	err := d.db.Close()
	d.db = nil

	return err
}

func (d *badgerDatabase) Close() error {
	// blockAll closes the database.
	return d.blockAll(func() error {
		return nil
	})
}

type blockAllCallback func() error

// blockAll closes the database and blocks any other routines from doing any other operations.
// Used for Drop() and Move() which can only run when the database is closed and no operations are running.
func (d *badgerDatabase) blockAll(callback blockAllCallback) error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()
	if err := d.close(); err != nil {
		return err
	}

	return callback()

}

func (d *badgerDatabase) Drop() error {
	return d.blockAll(func() error {
		return os.RemoveAll(d.getDatabasePath())
	})
}

func (d *badgerDatabase) Move(newPath string) error {
	return d.blockAll(func() error {
		if d.path == newPath {
			// Moving to itself - do nothing.
			return nil
		}

		// Remove any files and directories in the new path.
		if err := os.RemoveAll(newPath + "/" + d.name); err != nil {
			return err
		}

		if _, err := os.Stat(d.getDatabasePath()); os.IsNotExist(err) {
			// No database. Just change the path.
			d.path = newPath
			return nil
		}

		if err := os.MkdirAll(newPath+"/"+d.name, 0755); err != nil {
			return err
		}

		if err := copy.Copy(d.getDatabasePath(), newPath+"/"+d.name); err != nil {
			return err
		}

		if err := os.RemoveAll(d.getDatabasePath()); err != nil {
			log.Printf("[WARNING] failed to remove old database directory (%s)\n", d.getDatabasePath())
		}

		d.path = newPath
		d.options.Dir = d.getDatabasePath()
		d.options.ValueDir = d.options.Dir

		return nil
	})
}

func (d *badgerDatabase) Copy(newPath string) error {
	if d.path == newPath {
		// Copying to itself - do nothing.
		return nil
	}

	d.copyMapLock.Lock()
	if _, ok := d.copyMap[newPath]; ok {
		d.copyMapLock.Unlock()
		return &CopyInProgressError{}
	}

	d.copyMap[newPath] = true
	d.copyMapLock.Unlock()

	// Once the Copy function returns, remove the entry from the copyMap.
	defer func() {
		d.copyMapLock.Lock()
		delete(d.copyMap, newPath)
		d.copyMapLock.Unlock()
	}()

	// Don't want Close, Move or Drop to be executed while Copy is running.
	if err := d.acquire(); err != nil {
		return err
	}
	defer d.release()

	// Remove any files and directories in the new path.
	if err := os.RemoveAll(newPath + "/" + d.name); err != nil {
		return err
	}

	// Create a new database in the new path.
	newOptions := d.options
	newOptions.Dir = newPath + "/" + d.name
	newOptions.ValueDir = newOptions.Dir
	newDB, err := badger.Open(newOptions)
	if err != nil {
		return err
	}
	defer newDB.Close()

	// Create a backup file and dump all data to it.
	backupFile, err := os.CreateTemp("", "backup")
	if err != nil {
		return err
	}
	defer backupFile.Close()
	defer os.Remove(backupFile.Name())

	if _, err := d.db.Backup(backupFile, 0); err != nil {
		return err
	}

	if _, err := backupFile.Seek(0, io.SeekStart); err != nil {
		return err
	}

	// Load the backup to the new database.
	if err := newDB.Load(backupFile, 100); err != nil {
		return err
	}

	return nil
}

// Exists checks for the existence of the "MANIFEST" file.
func (d *badgerDatabase) Exists() (bool, error) {
	_, err := os.Stat(d.getDatabasePath() + "/MANIFEST")
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
