package main

import (
	"errors"
	"fmt"
	"log"
)

func main(){
	s:=NewStore(2)

	_=s.Set("key1","value1")
	_=s.Set("key2","value2")
	err:=s.Set("key1","value3")
	if err!=nil{
		if errors.Is(err,ErrMaxLimitReached){
			log.Println(err)
		}
	}
	err=s.Set("key4","value5")
	if err!=nil{
		if errors.Is(err,ErrMaxLimitReached){
			log.Println(err)
		}
	}

	value, err:=s.Get("key1")
	if err!=nil{
		if errors.Is(err, ErrKeyDoesNotExit){
			log.Println(err)
		}
		fmt.Println(err)
	}
	val:=s.Keys()
	fmt.Println(val,value)
}