package kvstore

type badgerItem struct {
	db    *badgerDatabase
	key   []byte
	value []byte
}

func (i *badgerItem) GetKey() []byte {
	return i.key
}

func (i *badgerItem) GetValue() []byte {
	return i.value
}

func (i *badgerItem) Create() error {
	return i.db.set(i.key, i.value, setModeCreate)
}

func (i *badgerItem) Update(newValue []byte) error {
	if err := i.db.set(i.key, newValue, setModeUpdate); err != nil {
		return err
	}
	i.value = newValue
	return nil
}

func (i *badgerItem) Upsert() error {
	return i.db.set(i.key, i.value, setModeUpsert)
}

func (i *badgerItem) Delete() error {
	return i.db.delete(i.key)
}
