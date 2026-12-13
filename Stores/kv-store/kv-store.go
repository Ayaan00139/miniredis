package kvstore

import (
	"fmt"
	"sort"
	"strconv"
	"sync"

	Errors "github.com/Ayaan00139/miniredis/Stores"
	store "github.com/Ayaan00139/miniredis/Stores"
)

type Store struct{
	mu sync.RWMutex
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	keys:=make([]string, 0, len(s.data))
	for key:=range s.data{
		keys=append(keys, key)
	}

	sort.Strings(keys)
	return keys
	
}

func (s *Store) Get(key string) (string, error){
	s.mu.RLock()
	defer s.mu.RUnlock()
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
	s.mu.Lock()
	defer s.mu.Unlock()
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
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data,key)
}

func (s *Store) Len() int{
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// func (s *Store) Rename(oldKey, newKey string) {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()
// 	if _, ok:=s.data[oldKey]; !ok{
// 		log.Printf("Value At Old Key Doesnt Exist")
// 	}
// 	s.data[newKey]=s.data[oldKey]
// 	delete(s.data,oldKey)
// }

// func (s *Store) Pop(key string) (string, bool) {
// 	val,ok:=s.data[key]
// 	defer delete(s.data,key)
// 	if !ok{
// 		return "", false
// 	}
// 	return val, true
// }

func (s *Store) Incr(key string) (int, error) {

	if key==""{
		return 0, store.ErrEmptyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok:=s.data[key]; !ok{
		s.data[key]="0"
	}
	value, err:=strconv.Atoi((s.data[key]))
	if err!=nil{
		return 0, fmt.Errorf("INCR: %q: %w ", key, err)
	}
	value++
	s.data[key]=strconv.Itoa(value)
	return value, nil
}
