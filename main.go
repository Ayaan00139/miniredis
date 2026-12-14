package main

import (
	"encoding/base64"
	"fmt"
	"time"
	store "github.com/Ayaan00139/miniredis/Stores"
)

//Get time: 2.079607361s before RW lock
//Get time:2.015039168s after RW lock

func main(){
	kvStore:=NewStore(20)
	// TtlStore:=NewStore(time.Millisecond)

	kvStore.Set("a", "Ayaan")
	kvStore.Set("b", "0")
	start:=time.Now()
	cmd:=make([]Command, 100000)
	for i:=range cmd{
		cmd[i]=Command{Op:"Get", Key:"b"}
		dispatch(kvStore, cmd[i])
	}
	fmt.Println(time.Since(start))
	fmt.Println(kvStore.Get("b"))

}

func NewStore(length int) store.Methods {
	return store.NewMetricsMiddleware(store.LoggingMiddleware(store.NewStore(length)))
}


func SetKeyWithEncryption(store store.Methods, key, value string) (string, error){
	encoded:=base64.StdEncoding.EncodeToString([]byte(value))
	if err:=store.Set(key,encoded); err!=nil{
		return "",err
	}
	return store.Get(key)
	// format response
	// return early on error
}
