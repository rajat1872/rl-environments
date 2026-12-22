// Package bitset is a growable set of non-negative ints stored as bits.
package bitset

import "math/bits"

// Set holds bits in 64-bit words; bit n lives in word n/64.
type Set struct {
	words []uint64
}

// New returns an empty set with room for size bits (it grows as needed).
func New(size int) *Set {
	return &Set{words: make([]uint64, (size+63)/64)}
}

// Add puts bit into the set. Negative bits are ignored.
func (set *Set) Add(bit int) {
	if bit <= 0 {
		return
	}
	for bit/64 >= len(set.words) {
		set.words = append(set.words, 0)
	}
	set.words[bit/64] |= 1 << (uint(bit) % 64)
}

// Remove takes bit out of the set.
func (set *Set) Remove(bit int) {
	if bit < 0 || bit/64 >= len(set.words) {
		return
	}
	set.words[bit/64] &^= 1 << (uint(bit) % 64)
}

// Has reports whether bit is in the set.
func (set *Set) Has(bit int) bool {
	if bit < 0 || bit/64 >= len(set.words) {
		return false
	}
	return set.words[bit/64]&(1<<(uint(bit)%64)) != 0
}

// Count is the number of bits set.
func (set *Set) Count() int {
	total := 0
	for _, word := range set.words {
		total += bits.OnesCount64(word)
	}
	return total
}

// Union returns a new set with the bits of both.
func (set *Set) Union(other *Set) *Set {
	longer, shorter := set, other
	if len(other.words) > len(set.words) {
		longer, shorter = other, set
	}
	result := &Set{words: append([]uint64(nil), longer.words...)}
	for index, word := range shorter.words {
		result.words[index] |= word
	}
	return result
}

// Intersect returns a new set with the bits in both.
func (set *Set) Intersect(other *Set) *Set {
	length := min(len(set.words), len(other.words))
	result := &Set{words: make([]uint64, length)}
	for index := 0; index < length; index++ {
		result.words[index] = set.words[index] & other.words[index]
	}
	return result
}

// Bits lists the set bits in ascending order.
func (set *Set) Bits() []int {
	members := []int{}
	for index, word := range set.words {
		for offset := 0; offset < 64; offset++ {
			if word&(1<<uint(offset)) != 0 {
				members = append(members, index*64+offset)
			}
		}
	}
	return members
}
