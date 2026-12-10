package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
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
	store := NewStore()
	got:=store.Keys()
	if len(got)!=0{
		t.Errorf("Keys() on empty store: %v but we wanted 0", got)
	}
} 

func TestSetGet_RoundTrip(t *testing.T) {
	store:=NewStore()
	store.Set("Hello","World")
	val,ok:=store.Get("Hello")
	if !ok || val!="World"{
		t.Errorf("Get wanted %v but returned %v", "World", val)
	}

	val,ok=store.Get("missed")
	if ok || val!=""{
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
			store := NewStore()
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := store.Len(); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, ok := store.Get(tc.deleteKey); ok {
				t.Errorf("after Delete(%q): key still present", tc.deleteKey)
			}
		})
	}
}