package kvstore

import (
	"fmt"
	"log"
	"sort"
	Errors "github.com/Ayaan00139/miniredis/Stores"
)

type Store struct{
	data map[string]string
	maxSize int // 0 = unlimited
}

func NewStore(maxSize int) *Store{
	return &Store{
		data: make(map[string]string),
		maxSize: maxSize,
	}
}

func (s *Store) Clone() *Store{
	cp:=&Store{
		data: make(map[string]string, len(s.data)),
		maxSize: s.maxSize ,
	}
	
	for k,v := range s.data{
		cp.data[k]=v
	}
	return cp
}

// returns every key we have, sorted alphabetically
func (s *Store) Keys() []string {
	
	
	keys:=make([]string, 0, len(s.data))
	for key:=range s.data{
		keys=append(keys, key)
	}

	sort.Strings(keys)
	return keys
	
}

func (s *Store) Get(key string) (string, error){
	if key==""{
		return "",Errors.ErrEmptyKey
	}

	value,ok:=s.data[key]
	if !ok{
		return "", Errors.ErrKeyDoesNotExit
	}
	return value,nil
}

func (s *Store) Set(key,value string)error{
	if key==""{
		return Errors.ErrEmptyKey
	}

	_,exist:=s.data[key]

	if s.maxSize>0 && len(s.data)>=s.maxSize && !exist{
		return fmt.Errorf("Set(%v): %w", key, Errors.ErrMaxLimitReached)
	}


	s.data[key]=value
	return nil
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