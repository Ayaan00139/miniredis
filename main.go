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

func main(){
	keyValueStore:=kvstore.NewStore(20)
	kvLogger:=LoggingMiddleware(keyValueStore)

	encrypted, err:=SetKeyWithEncryption(kvLogger, "a", "Encrypted Message")
	if err!=nil{
		log.Println(err)
		return
	}
	fmt.Println(encrypted)
	fmt.Println(kvLogger.Keys())

	ttlstore:=ttl.NewTTLStore(time.Millisecond)
	ttlLogger:=LoggingMiddleware(ttlstore)
	_, err=SetKeyWithEncryption(ttlLogger, "a", "Encrypted Message")
	if err!=nil{
		log.Println(err)
		return
	}
	// fmt.Println(encrypted)
	fmt.Println(ttlLogger.Keys())

	time.Sleep(time.Second)
	_,err=ttlLogger.Get("a")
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