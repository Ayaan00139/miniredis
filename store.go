package main

import (
	"sort"
	"log"
	"errors"
)

var ErrKeyDoesNotExit=errors.New("key does not exist")
var ErrEmptyKey=errors.New("Key Is Mandatory")

type Store struct{
	data map[string]string
}

func NewStore() *Store{
	return &Store{
		data: make(map[string]string),
	}
}

// returns every key we have, sorted alphabetically
func (s *Store) Keys() []string {
	
	
	keys:=make([]string, 0, len(s.data))
	for key, _:=range s.data{
		keys=append(keys, key)
	}

	sort.Strings(keys)
	return keys
	
}

func (s *Store) Get(key string) (string, error){
	if key==""{
		return "",ErrEmptyKey
	}

	value,ok:=s.data[key]
	if !ok{
		return "", ErrKeyDoesNotExit
	}
	return value,nil
}

func (s *Store) Set(key,value string){
	s.data[key]=value
}

func (s *Store) Delete(key string){
	delete(s.data,key)
}

func (s *Store) Len() int{
	return len(s.data)
}

func (s *Store) Rename(oldKey, newKey string) {
	if _, ok:=s.data[oldKey]; !ok{
		log.Printf("Value At Old Key Doesnt Exist")
	}
	s.data[newKey]=s.data[oldKey]
	delete(s.data,oldKey)
}

func (s *Store) Pop(key string) (string, bool) {
	val,ok:=s.data[key]
	defer delete(s.data,key)
	if !ok{
		return "", false
	}
	return val, true
}