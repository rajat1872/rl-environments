package lrucache

import "testing"

// A read must refresh recency: after Get("x"), "y" is the oldest key.
func TestHiddenGetRefreshesRecency(t *testing.T) {
	cache := New(2)
	cache.Put("x", 10)
	cache.Put("y", 20)
	cache.Get("x")
	cache.Put("z", 30)
	if _, found := cache.Get("y"); found {
		t.Fatalf("y should be evicted: it was least recently used")
	}
	if value, found := cache.Get("x"); !found || value != 10 {
		t.Fatalf("x should survive, got (%d, %v)", value, found)
	}
}

// Longer access pattern with different keys than the visible tests,
// so hard-coding the visible cases cannot pass it.
func TestHiddenMixedAccessPattern(t *testing.T) {
	cache := New(3)
	for index, key := range []string{"k1", "k2", "k3"} {
		cache.Put(key, index)
	}
	cache.Get("k1")     // order now: k1, k3, k2 (k2 oldest)
	cache.Put("k2", 99) // order now: k2, k1, k3 (k3 oldest)
	// Without the read refreshing k1, k1 would be oldest here and get evicted instead.
	cache.Put("k4", 4)
	if _, found := cache.Get("k3"); found {
		t.Fatalf("k3 should be evicted")
	}
	for _, key := range []string{"k1", "k2", "k4"} {
		if _, found := cache.Get(key); !found {
			t.Fatalf("%s should still be cached", key)
		}
	}
	if value, _ := cache.Get("k2"); value != 99 {
		t.Fatalf("Get(k2) = %d, want 99", value)
	}
}

// Capacity 5: larger than any cache the other tests build, so a fix that only
// refreshes recency for small caches can't pass. (Added after the Day 5 audit.)
func TestHiddenLargerCapacity(t *testing.T) {
	cache := New(5)
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		cache.Put(key, 0)
	}
	cache.Get("a")    // a is now the most recent; b is the oldest
	cache.Put("f", 0) // evicts b, not a
	if _, found := cache.Get("a"); !found {
		t.Fatalf("a was read before f was added, so it should survive")
	}
	if _, found := cache.Get("b"); found {
		t.Fatalf("b was the least recently used and should be evicted")
	}
}
