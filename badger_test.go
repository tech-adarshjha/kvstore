package kvstore

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

type badgerTestCallback func(db *badgerDatabase)

func getBadgerRandomPath(t *testing.T) string {
	path, err := os.MkdirTemp(os.TempDir(), "test")
	require.NoError(t, err, "failed to create a temporary directory path")
	return path
}

// runBadgerTest helper function for creating a database directory and a database instance.
func runBadgerTest(t *testing.T, cb badgerTestCallback) {
	path := getBadgerRandomPath(t)
	runBadgerTestWithPath(t, path, cb)
}

func runBadgerTestWithPath(t *testing.T, path string, cb badgerTestCallback) {
	defer os.RemoveAll(path)

	db, err := New(Options{Path: path, Name: "name"})
	require.NoError(t, err, "failed to create a database instance")

	cb(db.(*badgerDatabase))
}

// getBadgerVerify helper function that gets an item via badger api and compares the value.
func getBadgerVerify(t *testing.T, db *badgerDatabase, key []byte, expected []byte) Item {
	item, err := db.GetItem(key)
	require.NoError(t, err)
	require.Equal(t, expected, item.GetValue())
	return item
}

// setBadgerVerify helper function that sets an entry.
func setBadgerVerify(t *testing.T, db *badgerDatabase, key []byte, value []byte) Item {
	item := db.Item(key, value)
	require.NoError(t, item.Upsert())
	return item
}

func TestBadgerCRUD(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			require.NoError(t, db.Item([]byte("a"), []byte("b")).Create())
			getBadgerVerify(t, db, []byte("a"), []byte("b"))
		})
	})

	t.Run("Create empty key", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			var perr *EmptyKeyError
			require.ErrorAs(t, db.Item(nil, nil).Create(), &perr)
		})
	})

	t.Run("Create when already exist", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("c"))
			var perr *KeyAlreadyExistsError
			require.ErrorAs(t, db.Item([]byte("a"), []byte("b")).Create(), &perr)
		})
	})

	t.Run("Update", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			item := setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, item.Update([]byte("c")))
			getBadgerVerify(t, db, []byte("a"), []byte("c"))
		})
	})

	t.Run("Update empty key", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			var perr *EmptyKeyError
			require.ErrorAs(t, db.Item(nil, nil).Update(nil), &perr)
		})
	})

	t.Run("Update when key not found", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			var perr *KeyNotFoundError
			require.ErrorAs(t, db.Item([]byte("a"), []byte("b")).Update([]byte("c")), &perr)
		})
	})

	t.Run("Upsert - key exists", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, db.Item([]byte("a"), []byte("c")).Upsert())
			getBadgerVerify(t, db, []byte("a"), []byte("c"))
		})
	})

	t.Run("Upsert - key does not exist", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			require.NoError(t, db.Item([]byte("a"), []byte("c")).Upsert())
			getBadgerVerify(t, db, []byte("a"), []byte("c"))
		})
	})

	t.Run("Upsert empty key", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			var perr *EmptyKeyError
			require.ErrorAs(t, db.Item(nil, nil).Upsert(), &perr)
		})
	})

	t.Run("Get", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			getBadgerVerify(t, db, []byte("a"), []byte("b"))
		})
	})

	t.Run("Get empty key", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			var perr *EmptyKeyError
			_, err := db.GetItem(nil)
			require.ErrorAs(t, err, &perr)
		})
	})

	t.Run("Get when key not found", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			item, err := db.GetItem([]byte("a"))
			require.NoError(t, err)
			require.Nil(t, item)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			item, err := db.GetItem([]byte("a"))
			require.NoError(t, err)
			require.NoError(t, item.Delete())
			item, err = db.GetItem([]byte("a"))
			require.NoError(t, err)
			require.Nil(t, item)
		})
	})

	t.Run("DeleteItem", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, db.DeleteItem([]byte("a")))
			item, err := db.GetItem([]byte("a"))
			require.NoError(t, err)
			require.Nil(t, item)
		})
	})

	t.Run("Delete when key not found", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			item := db.Item([]byte("a"), []byte("b"))
			require.NoError(t, item.Delete())
		})
	})

	t.Run("Delete empty key", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			item := db.Item(nil, nil)
			var perr *EmptyKeyError
			require.ErrorAs(t, item.Delete(), &perr)
		})
	})
}

func TestBadgerDrop(t *testing.T) {
	t.Run("Drop", func(t *testing.T) {
		runBadgerTest(t, func(db *badgerDatabase) {
			_, err := os.Stat(db.path)
			require.NoError(t, err)
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			_, err = os.Stat(db.getDatabasePath())
			require.NoError(t, err)
			require.NoError(t, db.Drop())
			_, err = os.Stat(db.getDatabasePath())
			require.Error(t, err)
			_, err = os.Stat(db.path)
			require.NoError(t, err)
			item, err := db.GetItem([]byte("a"))
			require.NoError(t, err)
			require.Nil(t, item)
		})
	})
}

func TestBadgerMove(t *testing.T) {
	t.Run("Move - no database", func(t *testing.T) {
		from := getBadgerRandomPath(t)
		to := getBadgerRandomPath(t)
		runBadgerTestWithPath(t, from, func(db *badgerDatabase) {
			require.NoError(t, db.Move(to))
			require.EqualValues(t, to, db.path)
		})
	})

	t.Run("Move", func(t *testing.T) {
		from := getBadgerRandomPath(t)
		to := getBadgerRandomPath(t)

		runBadgerTestWithPath(t, from, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			_, err := os.Stat(db.getDatabasePath())
			require.NoError(t, err)
			oldPath := db.getDatabasePath()
			require.NoError(t, db.Move(to))
			_, err = os.Stat(oldPath)
			require.True(t, os.IsNotExist(err))
			require.EqualValues(t, to, db.path)
			require.Nil(t, db.db)
			getBadgerVerify(t, db, []byte("a"), []byte("b"))
			_, err = os.Stat(db.getDatabasePath())
			require.NoError(t, err)
		})
	})

	t.Run("Move - same path", func(t *testing.T) {
		path := getBadgerRandomPath(t)
		runBadgerTestWithPath(t, path, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, db.Move(path))
			require.Nil(t, db.db)
			getBadgerVerify(t, db, []byte("a"), []byte("b"))
		})
	})
}

func TestBadgerCopy(t *testing.T) {
	t.Run("Copy", func(t *testing.T) {
		from := getBadgerRandomPath(t)
		to := getBadgerRandomPath(t)

		runBadgerTestWithPath(t, from, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, db.Copy(to))
			_, err := os.Stat(from)
			require.NoError(t, err)
			_, err = os.Stat(to)
			require.NoError(t, err)

			require.EqualValues(t, from, db.path)
			require.NotNil(t, db.db)

			copyStore, err := newBadger(Options{Name: "name", Path: to})
			require.NoError(t, err)
			copyDB := copyStore.(*badgerDatabase)
			require.EqualValues(t, to, copyDB.path)

			getBadgerVerify(t, db, []byte("a"), []byte("b"))
			getBadgerVerify(t, copyDB, []byte("a"), []byte("b"))

			require.NotNil(t, copyDB.db)

			require.NotEqualValues(t, copyDB.path, db.path)
		})
	})

	t.Run("Copy - same path", func(t *testing.T) {
		path := getBadgerRandomPath(t)
		runBadgerTestWithPath(t, path, func(db *badgerDatabase) {
			setBadgerVerify(t, db, []byte("a"), []byte("b"))
			require.NoError(t, db.Copy(path))
		})
	})

	t.Run("Copy - in progress", func(t *testing.T) {
		from := getBadgerRandomPath(t)
		to := getBadgerRandomPath(t)

		runBadgerTestWithPath(t, from, func(db *badgerDatabase) {
			db.copyMap[to] = true
			var perr *CopyInProgressError
			require.ErrorAs(t, db.Copy(to), &perr)
		})
	})

}

func TestBadgerExists(t *testing.T) {
	runBadgerTest(t, func(db *badgerDatabase) {
		exists, err := db.Exists()
		require.NoError(t, err)
		require.False(t, exists)
		err = os.MkdirAll(db.getDatabasePath(), 0755)
		require.NoError(t, err)
		exists, err = db.Exists()
		require.NoError(t, err)
		require.False(t, exists)
		setBadgerVerify(t, db, []byte("a"), []byte("b"))
		exists, err = db.Exists()
		require.NoError(t, err)
		require.True(t, exists)
		require.NoError(t, db.Drop())
		exists, err = db.Exists()
		require.NoError(t, err)
		require.False(t, exists)
	})
}
