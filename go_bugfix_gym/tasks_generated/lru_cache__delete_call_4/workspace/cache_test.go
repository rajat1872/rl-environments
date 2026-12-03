package lrucache

import "testing"

func TestPutThenGet(t *testing.T) {
	cache := New(2)
	cache.Put("a", 1)
	value, found := cache.Get("a")
	if !found || value != 1 {
		t.Fatalf("Get(a) = (%d, %v), want (1, true)", value, found)
	}
}

func TestEvictsWhenFull(t *testing.T) {
	cache := New(1)
	cache.Put("a", 1)
	cache.Put("b", 2)
	if _, found := cache.Get("a"); found {
		t.Fatalf("a should have been evicted")
	}
	if cache.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", cache.Len())
	}
}
