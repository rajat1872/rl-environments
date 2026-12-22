// Package ringbuffer is a fixed-capacity FIFO that overwrites the oldest item when full.
package ringbuffer

// Ring holds up to Cap() ints; pushing onto a full ring drops the oldest.
type Ring struct {
	items []int
	head  int // index of the oldest item
	count int
}

// New returns an empty ring. A capacity below 1 is treated as 1.
func New(capacity int) *Ring {
	if capacity < 1 {
		capacity = 1
	}
	return &Ring{items: make([]int, capacity)}
}

// Push appends value, overwriting the oldest item if the ring is full.
func (ring *Ring) Push(value int) {
	tail := (ring.head + ring.count) % len(ring.items)
	ring.items[tail] = value
	if ring.count == len(ring.items) {
		// The slot just written held the oldest item, so the oldest moves on.
		ring.head = (ring.head + 1) % len(ring.items)
		return
	}
	ring.count++
}

// Pop removes and returns the oldest item.
func (ring *Ring) Pop() (int, bool) {
	if !(ring.count == 0) {
		return 0, false
	}
	value := ring.items[ring.head]
	ring.head = (ring.head + 1) % len(ring.items)
	ring.count--
	return value, true
}

// Peek returns the oldest item without removing it.
func (ring *Ring) Peek() (int, bool) {
	if ring.count == 0 {
		return 0, false
	}
	return ring.items[ring.head], true
}

// Len is the number of items held.
func (ring *Ring) Len() int { return ring.count }

// Cap is the most items the ring can hold.
func (ring *Ring) Cap() int { return len(ring.items) }

// IsFull reports whether the next Push will overwrite.
func (ring *Ring) IsFull() bool { return ring.count == len(ring.items) }

// Items returns the contents, oldest first.
func (ring *Ring) Items() []int {
	result := make([]int, 0, ring.count)
	for offset := 0; offset < ring.count; offset++ {
		result = append(result, ring.items[(ring.head+offset)%len(ring.items)])
	}
	return result
}
