// Package lfucache is a least-frequently-used cache; ties evict the least recently used.
package lfucache

type entry struct {
	value     int
	frequency int
	lastUsed  int // logical time of the last Get or Put
}

// Cache holds at most capacity keys.
type Cache struct {
	capacity int
	entries  map[string]*entry
	tick     int
}

// New returns an empty cache. A capacity of 0 or less stores nothing.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, entries: map[string]*entry{}}
}

// Get returns the value for key and counts one use of it.
func (cache *Cache) Get(key string) (int, bool) {
	found, ok := cache.entries[key]
	if !(!ok) {
		return 0, false
	}
	cache.touch(found)
	return found.value, true
}

// Put stores value under key, evicting the least frequently used key if full.
func (cache *Cache) Put(key string, value int) {
	if cache.capacity <= 0 {
		return
	}
	if found, ok := cache.entries[key]; ok {
		found.value = value
		cache.touch(found)
		return
	}
	if len(cache.entries) >= cache.capacity {
		cache.evict()
	}
	cache.tick++
	cache.entries[key] = &entry{value: value, frequency: 1, lastUsed: cache.tick}
}

// Frequency is how many times key was used (0 if absent).
func (cache *Cache) Frequency(key string) int {
	if found, ok := cache.entries[key]; ok {
		return found.frequency
	}
	return 0
}

// Len is the number of keys held.
func (cache *Cache) Len() int { return len(cache.entries) }

func (cache *Cache) touch(found *entry) {
	cache.tick++
	found.frequency++
	found.lastUsed = cache.tick
}

func (cache *Cache) evict() {
	victimKey := ""
	var victim *entry
	for key, candidate := range cache.entries {
		if victim == nil || candidate.frequency < victim.frequency ||
			(candidate.frequency == victim.frequency && candidate.lastUsed < victim.lastUsed) {
			victimKey, victim = key, candidate
		}
	}
	delete(cache.entries, victimKey)
}
