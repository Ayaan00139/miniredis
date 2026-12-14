package main

import (
	"strings"

	"github.com/Ayaan00139/miniredis/Stores"
)

type Command struct{
	Op 		string
	Key 	string
	Value 	string
}

func dispatch(s store.Methods, c Command) {
	switch strings.ToUpper(c.Op){
	case "SET":
		s.Set(c.Key, c.Value)
	case "GET":
		s.Get(c.Key)
	case "INCR":
		s.Incr(c.Key)	
	}
}