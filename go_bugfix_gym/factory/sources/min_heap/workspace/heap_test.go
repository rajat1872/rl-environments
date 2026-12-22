package minheap

import "testing"

func TestPopReturnsSmallest(t *testing.T) {
	heap := &Heap{}
	heap.Push(5)
	heap.Push(2)
	heap.Push(8)
	if value, ok := heap.Pop(); !ok || value != 2 {
		t.Fatalf("Pop() = %d, %v; want 2, true", value, ok)
	}
}

func TestLenCountsPushes(t *testing.T) {
	heap := &Heap{}
	heap.Push(1)
	heap.Push(1)
	if heap.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", heap.Len())
	}
}
