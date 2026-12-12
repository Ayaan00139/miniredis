package ttlstore

import (
	"fmt"
	"sort"
	"time"
	Errors "github.com/Ayaan00139/miniredis/Stores"
)

type TTLStore struct{
	data map[string]ttlEntry
	ttl time.Duration
}

type ttlEntry struct{
	value string
	expiresAt time.Time
}


func NewTTLStore(ttl time.Duration) *TTLStore{
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:ttl,
	}
}

// returns every key we have, sorted alphabetically
func (t *TTLStore) Set(key, value string) error {

	if key==""{
		return Errors.ErrEmptyKey
	}

	t.data[key]=ttlEntry{
		value:value, 
		expiresAt:time.Now().Add(t.ttl),
	}
	return nil
	
}

func (t *TTLStore) Get(key string) (string, error){
	if key==""{
		return "",Errors.ErrEmptyKey
	}

	entry,ok:=t.data[key]
	if !ok || time.Now().After(entry.expiresAt){
		delete(t.data,key)
		return "",fmt.Errorf("key %s does not exists",key)
	}
	return entry.value, nil
}

func (t *TTLStore) Keys() []string {
	
	
	keys:=make([]string, 0, len(t.data))
	for key:=range t.data{
		keys=append(keys, key)
	}

	sort.Strings(keys)
	return keys
	
}

func(t *TTLStore) Delete(key string){
	delete(t.data,key)
}

func (t *TTLStore) Len() int{
	return len(t.data)
}
