package lfucache

import "testing"

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenMissReturnsZeroFalse(t *testing.T) {
	defer failOnPanic(t)
	if value, ok := New(1).Get("x"); ok || value != 0 {
		t.Fatalf("Get(x) on empty = %d, %v; want 0, false", value, ok)
	}
}

func TestHiddenEvictsLeastFrequent(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("a")
	cache.Put("c", 3)
	if _, ok := cache.Get("b"); ok {
		t.Fatalf("b (used once) should be evicted before a (used twice)")
	}
}

func TestHiddenKeepsMoreFrequent(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("a")
	cache.Put("c", 3)
	if _, ok := cache.Get("a"); !ok {
		t.Fatalf("a (used twice) was evicted")
	}
}

func TestHiddenTieEvictsLeastRecent(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("c", 3)
	if _, ok := cache.Get("a"); ok {
		t.Fatalf("a and b tie on frequency; a is older and should be evicted")
	}
}

func TestHiddenTieUsesRecencyOfGets(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("b")
	cache.Get("a")
	cache.Put("c", 3)
	if _, ok := cache.Get("b"); ok {
		t.Fatalf("a and b both used twice; b was used longer ago and should be evicted")
	}
}

func TestHiddenUpdateChangesValue(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("a", 9)
	if value, _ := cache.Get("a"); value != 9 {
		t.Fatalf("Get(a) = %d after update, want 9", value)
	}
}

func TestHiddenUpdateDoesNotGrow(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Put("a", 2)
	if cache.Len() != 1 {
		t.Fatalf("Len() = %d after updating one key, want 1", cache.Len())
	}
}

func TestHiddenCapacityZeroStoresNothing(t *testing.T) {
	defer failOnPanic(t)
	cache := New(0)
	cache.Put("a", 1)
	if cache.Len() != 0 {
		t.Fatalf("capacity-0 cache stored a key")
	}
}

func TestHiddenCapacityOneReplaces(t *testing.T) {
	defer failOnPanic(t)
	cache := New(1)
	cache.Put("a", 1)
	cache.Put("b", 2)
	_, hasA := cache.Get("a")
	value, hasB := cache.Get("b")
	if hasA || !hasB || value != 2 {
		t.Fatalf("capacity 1: a=%v b=%v(%d); want only b=2", hasA, hasB, value)
	}
}

func TestHiddenNewEntryFrequencyIsOne(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	if got := cache.Frequency("a"); got != 1 {
		t.Fatalf("Frequency(a) = %d, want 1", got)
	}
}

func TestHiddenFrequencyCountsGetsAndUpdates(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Put("a", 1)
	cache.Get("a")
	cache.Put("a", 2)
	if got := cache.Frequency("a"); got != 3 {
		t.Fatalf("Frequency(a) = %d, want 3", got)
	}
}

func TestHiddenMissDoesNotCountAsUse(t *testing.T) {
	defer failOnPanic(t)
	cache := New(2)
	cache.Get("a")
	if got := cache.Frequency("a"); got != 0 {
		t.Fatalf("Frequency of an absent key = %d, want 0", got)
	}
}

func TestHiddenLenNeverExceedsCapacity(t *testing.T) {
	defer failOnPanic(t)
	cache := New(3)
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		cache.Put(key, 0)
	}
	if cache.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", cache.Len())
	}
}
