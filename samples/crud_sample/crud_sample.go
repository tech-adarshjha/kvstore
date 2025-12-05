package main

import (
	"fmt"
	"log"

	"kvstore"
)

func main() {
	store, err := kvstore.New(kvstore.Options{Name: "test_db"})
	if err != nil {
		log.Fatal(err)
	}

	// Drops(deletes) the store.
	if err := store.Drop(); err != nil {
		log.Fatal(err)
	}

	item := store.Item([]byte("key"), []byte("value"))
	item.Create()

	sameKeyItem := store.Item([]byte("key"), []byte("new_value"))
	sameKeyItem.Upsert()

	itemWithGet, _ := store.GetItem([]byte("key"))
	fmt.Println(string(itemWithGet.GetValue()))

	itemWithGet.Update([]byte("new_new_value"))
	fmt.Println(string(itemWithGet.GetValue()))

	// 2 ways to delete
	itemWithGet.Delete()
	store.DeleteItem([]byte("key"))
}
