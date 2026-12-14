package main

import (
	"encoding/base64"
	"fmt"
	store "github.com/Ayaan00139/miniredis/Stores"
)

//Get time: 2.079607361s before RW lock
//Get time:2.015039168s after RW lock

func main(){
	Values:=NewStore(100000)
	err:=ReadOnBoot(Values)
	if err!=nil{
		fmt.Println(err)
	}
	// cmd:=Command{Op:"SET", Key: "a", Value: "Ayaan"}
	// value,_:=dispatch(Values,cmd)
	// fmt.Println(value)
	// cmd=Command{Op:"Get", Key: "a", Value:""}
	// value,_=dispatch(Values,cmd)
	// fmt.Println(value)
	Values.Report()
}

func NewStore(length int) *store.MetricsMiddleware {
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
	// todo
	// wip
}
