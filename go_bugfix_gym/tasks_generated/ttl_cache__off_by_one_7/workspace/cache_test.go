package ttlcache

import (
	"testing"
	"time"
)

type fakeClock struct{ current time.Time }

func (clock *fakeClock) Now() time.Time { return clock.current }

func TestSetThenGet(t *testing.T) {
	clock := &fakeClock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	cache := New(time.Minute, clock.Now)
	cache.Set("k", "v")
	if value, ok := cache.Get("k"); !ok || value != "v" {
		t.Fatalf("Get(k) = %q, %v", value, ok)
	}
}

func TestExpiresLongAfterTTL(t *testing.T) {
	clock := &fakeClock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	cache := New(time.Minute, clock.Now)
	cache.Set("k", "v")
	clock.current = clock.current.Add(time.Hour)
	if _, ok := cache.Get("k"); ok {
		t.Fatalf("entry still there an hour after a 1 minute TTL")
	}
}
