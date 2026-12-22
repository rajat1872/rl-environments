// Package minheap is a binary min-heap of ints.
package minheap

// Heap pops its smallest value first.
type Heap struct {
	values []int
}

// FromSlice builds a heap from values without modifying the caller's slice.
func FromSlice(values []int) *Heap {
	heap := &Heap{values: append([]int(nil), values...)}
	for index := len(heap.values)/2 - 1; index >= 0; index-- {
		heap.siftDown(index)
	}
	return heap
}

// Push adds value.
func (heap *Heap) Push(value int) {
	heap.values = append(heap.values, value)
	heap.siftUp(len(heap.values) - 1)
}

// Pop removes and returns the smallest value.
func (heap *Heap) Pop() (int, bool) {
	if len(heap.values) == 0 {
		return 0, false
	}
	smallest := heap.values[0]
	last := len(heap.values) - 1
	heap.values[0] = heap.values[last]
	heap.values = heap.values[:last]
	if len(heap.values) > 0 {
		heap.siftDown(0)
	}
	return smallest, true
}

// Peek returns the smallest value without removing it.
func (heap *Heap) Peek() (int, bool) {
	if len(heap.values) == 0 {
		return 0, false
	}
	return heap.values[0], true
}

// Len is the number of values held.
func (heap *Heap) Len() int { return len(heap.values) }

// Drain pops everything, so the result is in ascending order.
func (heap *Heap) Drain() []int {
	sorted := make([]int, 0, len(heap.values))
	for heap.Len() > 0 {
		value, _ := heap.Pop()
		sorted = append(sorted, value)
	}
	return sorted
}

func (heap *Heap) siftUp(index int) {
	for index > 0 {
		parent := (index - 1) / 2
		if heap.values[parent] <= heap.values[index] {
			return
		}
		heap.values[parent], heap.values[index] = heap.values[index], heap.values[parent]
		index = parent
	}
}

func (heap *Heap) siftDown(index int) {
	for {
		left := 2*index + 1
		right := left + 1
		smallest := index
		if left < len(heap.values) && heap.values[left] < heap.values[smallest] {
			smallest = left
		}
		if right < len(heap.values) && heap.values[right] < heap.values[smallest] {
			smallest = right
		}
		if smallest == index {
			return
		}
		heap.values[index], heap.values[smallest] = heap.values[smallest], heap.values[index]
		index = smallest
	}
}
