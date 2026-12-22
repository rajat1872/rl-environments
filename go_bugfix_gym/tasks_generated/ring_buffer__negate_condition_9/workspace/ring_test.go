package ringbuffer

import "testing"

func TestPushThenPopIsFIFO(t *testing.T) {
	ring := New(3)
	ring.Push(1)
	ring.Push(2)
	if value, ok := ring.Pop(); !ok || value != 1 {
		t.Fatalf("Pop() = %d, %v; want 1, true", value, ok)
	}
}

func TestLenCountsItems(t *testing.T) {
	ring := New(4)
	ring.Push(7)
	ring.Push(8)
	if ring.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", ring.Len())
	}
}
