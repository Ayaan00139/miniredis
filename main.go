package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"time"

	store "github.com/Ayaan00139/miniredis/Stores"
	"github.com/Ayaan00139/miniredis/Stores/kv-store"
	ttl "github.com/Ayaan00139/miniredis/Stores/ttl-store"
)

type Storer interface{
	
}

func main(){
	keyValueStore:=kvstore.NewStore(20)

	encrypted, err:=SetKeyWithEncryption(keyValueStore, "a", "Encrypted Message")
	if err!=nil{
		log.Println(err)
		return
	}
	fmt.Println(encrypted)
	fmt.Println(keyValueStore.Keys())

	TtlStore:=ttl.NewTTLStore(time.Millisecond)
	encrypted, err=SetKeyWithEncryption(TtlStore, "a", "Encrypted Message")
	if err!=nil{
		log.Println(err)
		return
	}
	fmt.Println(encrypted)
	fmt.Println(keyValueStore.Keys())

	time.Sleep(time.Second)
	_,err=TtlStore.Get("a")
	if err!=nil{
		log.Println(err)
		return
	}
}

func SetKeyWithEncryption(store store.Storer, key, value string) (string, error){
	encoded:=base64.StdEncoding.EncodeToString([]byte(value))
	if err:=store.Set(key,encoded); err!=nil{
		return "",err
	}
	return store.Get(key)
}