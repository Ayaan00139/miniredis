package ttlstore

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	Errors "github.com/Ayaan00139/miniredis/Stores"
)

type TTLStore struct{
	mu sync.RWMutex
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
	t.mu.Lock()
	defer t.mu.Unlock()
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
	t.mu.RLock()
	defer t.mu.RUnlock()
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
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	keys:=make([]string, 0, len(t.data))
	for key:=range t.data{
		keys=append(keys, key)
	}

	sort.Strings(keys)
	return keys
	
}

func(t *TTLStore) Delete(key string){
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.data,key)
}

func (t *TTLStore) Len() int{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.data)
}

func (t *TTLStore) Incr(key string) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key==""{
		return 0, Errors.ErrEmptyKey
	}
	if _, ok:=t.data[key]; !ok{
		temp:=t.data[key]
		temp.value="0"
		temp.expiresAt=time.Now().Add(15*time.Minute)
		t.data[key]=temp
	}
	value, err:=strconv.Atoi(t.data[key].value)
	if err!=nil{
		return 0, fmt.Errorf("INCR: %q: %w ", key, err)
	}
	value++
	temp:=t.data[key]
	if time.Now().After(temp.expiresAt){
		return 0, fmt.Errorf("INCR: %q: Key Is Expired...", key)
	}
	temp.value=strconv.Itoa(value)
	t.data[key]=temp
	return value, nil
}
