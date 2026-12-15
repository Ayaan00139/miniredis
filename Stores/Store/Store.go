package store

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Store struct {
	mu        sync.RWMutex
	data      map[string]ttlEntry
	maxLength int
}

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

func BaseNewStore(length int) *Store {
	s:= &Store{
		data:      make(map[string]ttlEntry),
		maxLength: length,
	}
	s.Cleanup()
	return s
}

func (t *Store) Set(key, value string, ttl ...time.Duration) error {
	
	t.mu.Lock()
	defer t.mu.Unlock()

	if key == "" {
		return ErrEmptyKey
	}

	var d time.Duration
	if len(ttl) > 0 {
		d = ttl[0]
	}

	if d == 0 {
		t.data[key] = ttlEntry{
			value:     value,
			expiresAt: time.Time{},
		}
	} else {
		t.data[key] = ttlEntry{
			value:     value,
			expiresAt: time.Now().Add(d),
		}
	}
	return nil
}

func (t *Store) Get(key string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key == "" {
		return "", ErrEmptyKey
	}
	entry, ok := t.data[key]
	if !ok || (!entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt)) {
		delete(t.data, key)
		return "", fmt.Errorf("key %s does not exists", key)
	}
	return entry.value, nil
}

func (t *Store) Keys() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keys := make([]string, 0, len(t.data))
	for key := range t.data {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	return keys

}

func (t *Store) Delete(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.data, key)
}

func (t *Store) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.data)
}

func (t *Store) Incr(key string) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key == "" {
		return 0, ErrEmptyKey
	}
	temp := t.data[key]
	if _, ok := t.data[key]; !ok || (!temp.expiresAt.IsZero() && time.Now().After(temp.expiresAt)) {
		temp.value = "0"
		temp.expiresAt = time.Time{}
		t.data[key] = temp
	}
	value, err := strconv.Atoi(t.data[key].value)
	if err != nil {
		return 0, fmt.Errorf("INCR: %q: %w ", key, err)
	}
	value++
	temp2 := t.data[key]
	temp2.value = strconv.Itoa(value)
	t.data[key] = temp2
	return value, nil
}

func (t *Store) Cleanup() {
	go func() {
		for {
			time.Sleep(1 * time.Minute)
			t.mu.Lock()
			for k, v := range t.data {
				if !v.expiresAt.IsZero() && time.Now().After(v.expiresAt) {
					delete(t.data, k)
				}
			}
			t.mu.Unlock()
		}
	}()
}
