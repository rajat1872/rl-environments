package ttlcache

import (
	"testing"
	"time"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func newHiddenCache(ttl time.Duration) (*Cache, *fakeClock) {
	clock := &fakeClock{time.Date(2026, 7, 1, 8, 0, 0, 0, time.UTC)}
	return New(ttl, clock.Now), clock
}

func TestHiddenLiveJustBeforeExpiry(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("k", "v")
	clock.current = clock.current.Add(10*time.Second - time.Nanosecond)
	if _, ok := cache.Get("k"); !ok {
		t.Fatalf("entry gone 1ns before its TTL")
	}
}

func TestHiddenExpiresExactlyAtTTL(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("k", "v")
	clock.current = clock.current.Add(10 * time.Second)
	if _, ok := cache.Get("k"); ok {
		t.Fatalf("entry still there at exactly its TTL")
	}
}

func TestHiddenMissingKey(t *testing.T) {
	defer failOnPanic(t)
	cache, _ := newHiddenCache(time.Second)
	if value, ok := cache.Get("nope"); ok || value != "" {
		t.Fatalf("Get(nope) = %q, %v", value, ok)
	}
}

func TestHiddenSetRefreshesExpiry(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("k", "v1")
	clock.current = clock.current.Add(8 * time.Second)
	cache.Set("k", "v2")
	clock.current = clock.current.Add(8 * time.Second)
	if value, ok := cache.Get("k"); !ok || value != "v2" {
		t.Fatalf("Get(k) = %q, %v; the second Set should restart the TTL", value, ok)
	}
}

func TestHiddenLenSkipsExpired(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("old", "1")
	clock.current = clock.current.Add(6 * time.Second)
	cache.Set("new", "2")
	clock.current = clock.current.Add(5 * time.Second)
	if got := cache.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
}

func TestHiddenPurgeRemovesOnlyExpired(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("old", "1")
	clock.current = clock.current.Add(6 * time.Second)
	cache.Set("new", "2")
	clock.current = clock.current.Add(5 * time.Second)
	cache.Purge()
	if _, ok := cache.Get("new"); !ok {
		t.Fatalf("Purge removed a live entry")
	}
}

func TestHiddenPurgeReturnsCount(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(time.Second)
	cache.Set("a", "1")
	cache.Set("b", "2")
	clock.current = clock.current.Add(time.Second)
	cache.Set("c", "3")
	if got := cache.Purge(); got != 2 {
		t.Fatalf("Purge() = %d, want 2", got)
	}
}

func TestHiddenTTLRemaining(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(10 * time.Second)
	cache.Set("k", "v")
	clock.current = clock.current.Add(3 * time.Second)
	if got := cache.TTL("k"); got != 7*time.Second {
		t.Fatalf("TTL(k) = %v, want 7s", got)
	}
}

func TestHiddenTTLMissingIsZero(t *testing.T) {
	defer failOnPanic(t)
	cache, _ := newHiddenCache(time.Second)
	if got := cache.TTL("nope"); got != 0 {
		t.Fatalf("TTL(nope) = %v, want 0", got)
	}
}

func TestHiddenTTLExpiredIsZero(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(time.Second)
	cache.Set("k", "v")
	clock.current = clock.current.Add(time.Minute)
	if got := cache.TTL("k"); got != 0 {
		t.Fatalf("TTL of an expired key = %v, want 0", got)
	}
}

func TestHiddenDeleteRemovesLiveEntry(t *testing.T) {
	defer failOnPanic(t)
	cache, _ := newHiddenCache(time.Minute)
	cache.Set("k", "v")
	if !cache.Delete("k") {
		t.Fatalf("Delete(k) = false for a live key")
	}
	if _, ok := cache.Get("k"); ok {
		t.Fatalf("key still there after Delete")
	}
}

func TestHiddenDeleteExpiredReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	cache, clock := newHiddenCache(time.Second)
	cache.Set("k", "v")
	clock.current = clock.current.Add(time.Minute)
	if cache.Delete("k") {
		t.Fatalf("Delete of an expired key = true")
	}
}

func TestHiddenOverwriteReplacesValue(t *testing.T) {
	defer failOnPanic(t)
	cache, _ := newHiddenCache(time.Minute)
	cache.Set("k", "one")
	cache.Set("k", "two")
	if value, _ := cache.Get("k"); value != "two" || cache.Len() != 1 {
		t.Fatalf("Get(k) = %q with Len %d; want two with Len 1", value, cache.Len())
	}
}
