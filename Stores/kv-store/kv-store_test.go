package kvstore

import (
	"errors"
	"log"
	"reflect"
	"sync"
	"testing"
	Errors "github.com/Ayaan00139/miniredis/Stores"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore(0)
	store.Set("charlie","3")
	store.Set("alpha","4")
	store.Set("bravo","5")

	got:=store.Keys()
	want:=[]string{"alpha","bravo","charlie"}

	if !reflect.DeepEqual(got, want){
		t.Errorf("Keys want: %v but got : %v", want , got)
	}
} 

func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore(0)
	got:=store.Keys()
	if len(got)!=0{
		t.Errorf("Keys() on empty store: %v but we wanted 0", got)
	}
} 

func TestSetGet_EmptyKeys(t *testing.T) {
	store := NewStore(0)
	_,err:=store.Get("")
	if !errors.Is(err,Errors.ErrEmptyKey){
		t.Errorf("Get(\"\") Failed")
	}
} 
func TestSet_MaxLength(t *testing.T) {
	store := NewStore(2)
	err:=store.Set("a","1")
	if err!=nil{
		if errors.Is(err,Errors.ErrMaxLimitReached){
			log.Println(err)
		}
	}
	err=store.Set("b","2")
	if err!=nil{
		if errors.Is(err,Errors.ErrMaxLimitReached){
			log.Println(err)
		}
	}
	err=store.Set("a","4")
	if err!=nil{
		if errors.Is(err,Errors.ErrMaxLimitReached){
			log.Println(err)
		}
	}
	err=store.Set("a","4")
	if err!=nil{
		if errors.Is(err,Errors.ErrMaxLimitReached){
			log.Println(err)
		}
	}
} 

func TestSetGet_RoundTrip(t *testing.T) {
	store:=NewStore(0)
	store.Set("Hello","World")
	val,err:=store.Get("Hello")
	if val!="World"{
		t.Errorf("Get wanted %v but returned %v", "World", val)
	}
	if err!=nil{
		t.Errorf("Got Error: %v", err)
	}

	val,err=store.Get("missed")
	if err==nil{
		t.Errorf("Get(\"missed\") expected error, got nil")
	}
	if val!=""{
		t.Errorf("Get () Failed")
	}
	val,err=store.Get("")
	if err==nil{
		t.Errorf("Get(\"\") expected error, got nil")
	}
	if val!=""{
		t.Errorf("Get () Failed")
	}
} 

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		setup     map[string]string
		deleteKey string
		wantLen   int
	}{
		{"deletes existing key", map[string]string{"a": "1", "b": "2"}, "a", 1},
		{"no-op on missing key", map[string]string{"a": "1"}, "x", 1},
		{"no-op on empty store", map[string]string{}, "x", 0},
		{"deletes last remaining key", map[string]string{"only": "value"}, "only", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(0)
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := store.Len(); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, err := store.Get(tc.deleteKey); err==nil {
				t.Errorf("after Delete(%q): key still present", tc.deleteKey)
			}
		})
	}
}

func TestIncr(t *testing.T) {
	s := NewStore(10)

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
	s := NewStore(10)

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