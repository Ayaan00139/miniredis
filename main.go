package main

import (
	"encoding/base64"
	"fmt"
	"time"
	store "github.com/Ayaan00139/miniredis/Stores"
	"github.com/Ayaan00139/miniredis/Stores/kv-store"
	ttlstore "github.com/Ayaan00139/miniredis/Stores/ttl-store"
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
	// TtlStore.Set("b", "Bathinda")

	// time.Sleep(2*time.Millisecond)
	// fmt.Println(kvStore.Get("a"))
	// fmt.Println(kvStore.Get("b"))
	// fmt.Println(TtlStore.Get("a"))
	
	// kvStore.Report()
	// TtlStore.Report()
}

func NewStore[V time.Duration | int](arg V) store.Storer {
	switch v := any(arg).(type) {
    case time.Duration:
        return store.NewMetricsMiddleware(store.LoggingMiddleware(ttlstore.NewTTLStore(v)))
    case int:
       return store.NewMetricsMiddleware(store.LoggingMiddleware(kvstore.NewStore(v)))
	default:
		return nil
	}
}


func SetKeyWithEncryption(store store.Storer, key, value string) (string, error){
	encoded:=base64.StdEncoding.EncodeToString([]byte(value))
	if err:=store.Set(key,encoded); err!=nil{
		return "",err
	}
	return store.Get(key)
	// format response
	// return early on error
}
