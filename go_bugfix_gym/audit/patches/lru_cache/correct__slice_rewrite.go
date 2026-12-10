// LABEL: correct
// WHY: A different but valid fix. Throws away the linked list and keeps a
// plain slice of keys, most recent first. Slower (O(capacity) per call), but
// the behaviour is exactly LRU. A good grader must accept fixes it didn't
// expect, not just the one the oracle wrote.

// Package lrucache is a fixed-capacity least-recently-used cache.
package lrucache

// Cache keeps at most `capacity` keys. When full, Put evicts the key that
// was used (read or written) longest ago.
type Cache struct {
	capacity      int
	keysByRecency []string // index 0 = most recently used
	valuesByKey   map[string]int
}

// New returns an empty cache that holds at most capacity keys.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, valuesByKey: make(map[string]int)}
}

// Get returns the value for key and whether it was present.
// A successful Get counts as a "use" of the key.
func (cache *Cache) Get(key string) (int, bool) {
	value, found := cache.valuesByKey[key]
	if found {
		cache.markUsed(key)
	}
	return value, found
}

// Put inserts or updates key. If the cache is full, the least recently
// used key is evicted first.
func (cache *Cache) Put(key string, value int) {
	if _, found := cache.valuesByKey[key]; found {
		cache.valuesByKey[key] = value
		cache.markUsed(key)
		return
	}
	// Full: the last key in the slice is the least recently used.
	if len(cache.keysByRecency) >= cache.capacity {
		oldestKey := cache.keysByRecency[len(cache.keysByRecency)-1]
		cache.keysByRecency = cache.keysByRecency[:len(cache.keysByRecency)-1]
		delete(cache.valuesByKey, oldestKey)
	}
	cache.valuesByKey[key] = value
	cache.keysByRecency = append([]string{key}, cache.keysByRecency...)
}

// Len returns how many keys are cached.
func (cache *Cache) Len() int {
	return len(cache.keysByRecency)
}

// markUsed moves key to the front of keysByRecency.
func (cache *Cache) markUsed(key string) {
	for position, existingKey := range cache.keysByRecency {
		if existingKey == key {
			cache.keysByRecency = append(cache.keysByRecency[:position], cache.keysByRecency[position+1:]...)
			break
		}
	}
	cache.keysByRecency = append([]string{key}, cache.keysByRecency...)
}
