package ringbuffer

import (
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenPopEmptyReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	if value, ok := New(2).Pop(); ok || value != 0 {
		t.Fatalf("Pop() on empty = %d, %v; want 0, false", value, ok)
	}
}

func TestHiddenPeekDoesNotRemove(t *testing.T) {
	defer failOnPanic(t)
	ring := New(2)
	ring.Push(5)
	ring.Peek()
	if ring.Len() != 1 {
		t.Fatalf("Len() after Peek = %d, want 1", ring.Len())
	}
}

func TestHiddenPeekReturnsOldest(t *testing.T) {
	defer failOnPanic(t)
	ring := New(3)
	ring.Push(5)
	ring.Push(6)
	if value, ok := ring.Peek(); !ok || value != 5 {
		t.Fatalf("Peek() = %d, %v; want 5, true", value, ok)
	}
}

func TestHiddenPeekEmptyReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	if value, ok := New(1).Peek(); ok || value != 0 {
		t.Fatalf("Peek() on empty = %d, %v; want 0, false", value, ok)
	}
}

func TestHiddenOverwritesOldestWhenFull(t *testing.T) {
	defer failOnPanic(t)
	ring := New(2)
	ring.Push(1)
	ring.Push(2)
	ring.Push(3)
	if value, _ := ring.Pop(); value != 2 {
		t.Fatalf("Pop() after overwrite = %d, want 2", value)
	}
}

func TestHiddenLenStaysAtCapacityWhenOverwriting(t *testing.T) {
	defer failOnPanic(t)
	ring := New(2)
	for value := 0; value < 5; value++ {
		ring.Push(value)
	}
	if ring.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", ring.Len())
	}
}

func TestHiddenItemsOldestFirstAfterWrap(t *testing.T) {
	defer failOnPanic(t)
	ring := New(3)
	for value := 1; value <= 5; value++ {
		ring.Push(value)
	}
	if got := ring.Items(); !reflect.DeepEqual(got, []int{3, 4, 5}) {
		t.Fatalf("Items() = %v, want [3 4 5]", got)
	}
}

func TestHiddenCapacityOneKeepsNewest(t *testing.T) {
	defer failOnPanic(t)
	ring := New(1)
	ring.Push(1)
	ring.Push(9)
	if value, _ := ring.Pop(); value != 9 {
		t.Fatalf("Pop() = %d, want 9", value)
	}
}

func TestHiddenIsFullAtCapacity(t *testing.T) {
	defer failOnPanic(t)
	ring := New(2)
	ring.Push(1)
	if ring.IsFull() {
		t.Fatalf("IsFull() with 1 of 2 = true")
	}
	ring.Push(2)
	if !ring.IsFull() {
		t.Fatalf("IsFull() with 2 of 2 = false")
	}
}

func TestHiddenZeroCapacityClampedToOne(t *testing.T) {
	defer failOnPanic(t)
	if got := New(0).Cap(); got != 1 {
		t.Fatalf("New(0).Cap() = %d, want 1", got)
	}
}

func TestHiddenCapReportsCapacity(t *testing.T) {
	defer failOnPanic(t)
	if got := New(5).Cap(); got != 5 {
		t.Fatalf("Cap() = %d, want 5", got)
	}
}

func TestHiddenPopAfterWrapKeepsOrder(t *testing.T) {
	defer failOnPanic(t)
	ring := New(3)
	ring.Push(1)
	ring.Push(2)
	ring.Pop()
	ring.Push(3)
	ring.Push(4)
	got := []int{}
	for ring.Len() > 0 {
		value, _ := ring.Pop()
		got = append(got, value)
	}
	if !reflect.DeepEqual(got, []int{2, 3, 4}) {
		t.Fatalf("popped %v, want [2 3 4]", got)
	}
}
