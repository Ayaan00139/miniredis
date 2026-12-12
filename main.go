package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"Ayaan00139/Stores/kv-store"
)

type Storer interface{
	Store
	TTLStore
}

func main(){
	keyValueStore:=NewStore(20)

	encrypted, err:=SetKeyWithEncryption(*keyValueStore, "a", "Encrypted Message")
	if err!=nil{
		log.Println(err)
		return
	}
	fmt.Println(encrypted)
	fmt.Println(keyValueStore.Keys())
}

func SetKeyWithEncryption(store store.Storer, key, value string) (string, error){
	encoded:=base64.StdEncoding.EncodeToString([]byte(value))
	if err:=store.Set(key,encoded); err!=nil{
		return "",err
	}
	return store.Get(key)
}