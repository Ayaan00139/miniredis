package main

import "fmt"

func main(){
	s:=NewStore()
	s.Set("key1","value1")
	s.Delete("key1")

	value, err:=s.Get("key1")
	if err!=nil{
		fmt.Println(err)
	}
	fmt.Println(value)
}