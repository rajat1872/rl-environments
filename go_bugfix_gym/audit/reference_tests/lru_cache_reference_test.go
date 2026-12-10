package lrucache

// A second judge for the LRU task, independent of the hidden tests: thousands of
// random Put/Get sequences, each checked step by step against the simplest LRU
// that can be written (a slice of keys, most recent first).

import (
	"math/rand"
	"testing"
)

// referenceLRU is deliberately naive so it is easy to trust by reading it.
type referenceLRU struct {
	capacity      int
	keysByRecency []string // index 0 = most recently used
	valuesByKey   map[string]int
}

func newReferenceLRU(capacity int) *referenceLRU {
	return &referenceLRU{capacity: capacity, valuesByKey: map[string]int{}}
}

// moveToFront marks key as the most recently used.
func (reference *referenceLRU) moveToFront(key string) {
	for position, existingKey := range reference.keysByRecency {
		if existingKey == key {
			reference.keysByRecency = append(reference.keysByRecency[:position], reference.keysByRecency[position+1:]...)
			break
		}
	}
	reference.keysByRecency = append([]string{key}, reference.keysByRecency...)
}

func (reference *referenceLRU) get(key string) (int, bool) {
	value, found := reference.valuesByKey[key]
	if found {
		reference.moveToFront(key)
	}
	return value, found
}

func (reference *referenceLRU) put(key string, value int) {
	if _, found := reference.valuesByKey[key]; !found && len(reference.keysByRecency) >= reference.capacity {
		oldestKey := reference.keysByRecency[len(reference.keysByRecency)-1]
		reference.keysByRecency = reference.keysByRecency[:len(reference.keysByRecency)-1]
		delete(reference.valuesByKey, oldestKey)
	}
	reference.valuesByKey[key] = value
	reference.moveToFront(key)
}

func TestReferenceRandomOperations(t *testing.T) {
	randomSource := rand.New(rand.NewSource(1)) // fixed seed: same sequences every run
	keyPool := []string{"a", "b", "c", "d", "e", "f", "g", "h"}

	for trial := 0; trial < 2000; trial++ {
		capacity := 1 + randomSource.Intn(6) // 1..6, wider than the tests' 1..3
		candidate := New(capacity)
		reference := newReferenceLRU(capacity)

		for operation := 0; operation < 40; operation++ {
			key := keyPool[randomSource.Intn(len(keyPool))]
			if randomSource.Intn(2) == 0 {
				value := randomSource.Intn(1000)
				candidate.Put(key, value)
				reference.put(key, value)
			} else {
				gotValue, gotFound := candidate.Get(key)
				wantValue, wantFound := reference.get(key)
				if gotValue != wantValue || gotFound != wantFound {
					t.Fatalf("trial %d, capacity %d, op %d: Get(%q) = (%d, %v), want (%d, %v)",
						trial, capacity, operation, key, gotValue, gotFound, wantValue, wantFound)
				}
			}
			if candidate.Len() != len(reference.keysByRecency) {
				t.Fatalf("trial %d, op %d: Len() = %d, want %d", trial, operation, candidate.Len(), len(reference.keysByRecency))
			}
		}
	}
}
