package lfucache

import "testing"

func TestPutThenGet(t *testing.T) {
	cache := New(2)
	cache.Put("a", 1)
	if value, ok := cache.Get("a"); !ok || value != 1 {
		t.Fatalf("Get(a) = %d, %v; want 1, true", value, ok)
	}
}

func TestLenCountsKeys(t *testing.T) {
	cache := New(3)
	cache.Put("a", 1)
	cache.Put("b", 2)
	if cache.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", cache.Len())
	}
}
