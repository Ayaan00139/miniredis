package tests

import (
	"sync"
	"testing"
	"time"

	engine "github.com/Ayaan00139/miniredis/Stores/engine"
)

func TestSetAndGet(t *testing.T) {
	s := engine.NewStore(10)

	if err := s.Set("a", "Ayaan"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := s.Get("a")
	if err != nil || got != "Ayaan" {
		t.Fatalf("expected Ayaan, got %q (err: %v)", got, err)
	}
}

func TestSetWithTTL(t *testing.T) {
	s := engine.NewStore(10)

	if err := s.Set("temp", "val", 40*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, err := s.Get("temp"); err != nil || got != "val" {
		t.Fatalf("expected val before expiry, got %q (err: %v)", got, err)
	}

	time.Sleep(50 * time.Millisecond)
	if _, err := s.Get("temp"); err == nil {
		t.Fatal("expected error after TTL expiry, got nil")
	}
}

func TestDeleteLenKeys(t *testing.T) {
	s := engine.NewStore(10)
	s.Set("k1", "v1")
	s.Set("k2", "v2")

	if s.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", s.Len())
	}
	if len(s.Keys()) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(s.Keys()))
	}

	s.Delete("k1")
	if s.Len() != 1 {
		t.Fatalf("expected Len 1 after delete, got %d", s.Len())
	}
}

func TestIncr(t *testing.T) {
	s := engine.NewStore(10)

	val, err := s.Incr("views")
	if err != nil || val != 1 {
		t.Fatalf("expected 1, got %d (err: %v)", val, err)
	}

	val, err = s.Incr("views")
	if err != nil || val != 2 {
		t.Fatalf("expected 2, got %d (err: %v)", val, err)
	}

	s.Set("name", "Ayaan")
	if _, err := s.Incr("name"); err == nil {
		t.Fatal("expected error for non-integer value, got nil")
	}

	if _, err := s.Incr(""); err == nil {
		t.Fatal("expected error for empty key, got nil")
	}
}

func TestIncrConcurrent(t *testing.T) {
	s := engine.NewStore(10)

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
