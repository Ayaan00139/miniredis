package ttlstore

import (
	"sync"
	"testing"
	"time"
)

func TestTTLStore_GetBeforeExpiry(t *testing.T) {
	s:= NewTTLStore(1 * time.Second) 
	_ = s.Set("k", "v")

	got, err := s.Get("k")
	if err != nil || got != "v" {
		t.Fatalf("expected v, got %q %v", got, err)
	}
}

func TestTTLStore_GetAfterExpiry(t *testing.T) {
	s:= NewTTLStore(50* time.Millisecond)
	_ = s.Set("k", "v")

	time.Sleep(100 * time.Millisecond)

	_, err := s.Get("k")
	if err == nil {
		t.Fatal("expected error after TTL, got nil")
	}
}
func TestTTLStore_ExpiredKeyEvicted(t *testing.T) {
	s:= NewTTLStore(50 * time.Millisecond)

	_ = s.Set("k", "v")

	time.Sleep(100*time.Millisecond)
	_ ,_ = s.Get("k")
	if s.Len()!=0{
		t.Fatal("expected no elements in the store")
	}
}

func TestTTLIncr(t *testing.T) {
	s := NewTTLStore(50 * time.Millisecond)

	val, err := s.Incr("views")
	if err != nil || val != 1 {
		t.Fatalf("expected 1, got %d (err: %v)", val, err)
	}

	val, err = s.Incr("views")
	if err != nil || val != 2 {
		t.Fatalf("expected 2, got %d (err: %v)", val, err)
	}

	time.Sleep(60 * time.Millisecond)
	val, err = s.Incr("views")
	if err != nil || val != 1 {
		t.Fatalf("expected 1 after expiry, got %d (err: %v)", val, err)
	}

	s.Set("name", "Ayaan")
	if _, err := s.Incr("name"); err == nil {
		t.Fatal("expected error for non-integer value, got nil")
	}

	if _, err := s.Incr(""); err == nil {
		t.Fatal("expected error for empty key, got nil")
	}
}

func TestTTLIncrConcurrent(t *testing.T) {
	s := NewTTLStore(time.Second)

	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Incr("views"); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	got, err := s.Get("views")
	if err != nil || got != "1000" {
		t.Fatalf("expected 1000, got %q (err: %v)", got, err)
	}
}