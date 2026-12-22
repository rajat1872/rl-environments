// Package ttlcache is a string cache whose entries expire after a fixed time-to-live.
package ttlcache

import "time"

type item struct {
	value     string
	expiresAt time.Time
}

// Cache reads the time from an injected clock, so tests control expiry.
type Cache struct {
	ttl   time.Duration
	now   func() time.Time
	items map[string]item
}

// New returns an empty cache whose entries live for ttl.
func New(ttl time.Duration, now func() time.Time) *Cache {
	return &Cache{ttl: ttl, now: now, items: map[string]item{}}
}

// Set stores value and (re)starts its time-to-live.
func (cache *Cache) Set(key, value string) {
	cache.items[key] = item{value: value, expiresAt: cache.now().Add(cache.ttl)}
}

// Get returns a live value. An entry is gone from the instant it expires.
func (cache *Cache) Get(key string) (string, bool) {
	found, ok := cache.items[key]
	if !ok || !cache.now().Before(found.expiresAt) {
		delete(cache.items, key)
		return "", false
	}
	return found.value, true
}

// TTL is how long key has left (0 if it is missing or expired).
func (cache *Cache) TTL(key string) time.Duration {
	found, ok := cache.items[key]
	if !ok {
		return 0
	}
	remaining := found.expiresAt.Sub(cache.now())
	if !(remaining < 0) {
		return 0
	}
	return remaining
}

// Delete removes key and reports whether a live entry was there.
func (cache *Cache) Delete(key string) bool {
	_, live := cache.Get(key)
	delete(cache.items, key)
	return live
}

// Len counts live entries.
func (cache *Cache) Len() int {
	count := 0
	now := cache.now()
	for _, entry := range cache.items {
		if now.Before(entry.expiresAt) {
			count++
		}
	}
	return count
}

// Purge drops expired entries and returns how many it dropped.
func (cache *Cache) Purge() int {
	removed := 0
	now := cache.now()
	for key, entry := range cache.items {
		if !now.Before(entry.expiresAt) {
			delete(cache.items, key)
			removed++
		}
	}
	return removed
}
