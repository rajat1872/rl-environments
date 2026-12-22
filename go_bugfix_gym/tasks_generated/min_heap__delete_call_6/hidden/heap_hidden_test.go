package minheap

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
	if value, ok := (&Heap{}).Pop(); ok || value != 0 {
		t.Fatalf("Pop() on empty = %d, %v; want 0, false", value, ok)
	}
}

func TestHiddenPeekEmptyReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	if value, ok := (&Heap{}).Peek(); ok || value != 0 {
		t.Fatalf("Peek() on empty = %d, %v; want 0, false", value, ok)
	}
}

func TestHiddenPeekDoesNotRemove(t *testing.T) {
	defer failOnPanic(t)
	heap := &Heap{}
	heap.Push(4)
	heap.Push(3)
	if value, _ := heap.Peek(); value != 3 || heap.Len() != 2 {
		t.Fatalf("Peek() = %d with Len %d; want 3 with Len 2", value, heap.Len())
	}
}

func TestHiddenDrainIsAscending(t *testing.T) {
	defer failOnPanic(t)
	heap := &Heap{}
	for _, value := range []int{9, 4, 7, 1, 8, 2, 6, 3, 5} {
		heap.Push(value)
	}
	if got := heap.Drain(); !reflect.DeepEqual(got, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Fatalf("Drain() = %v", got)
	}
}

func TestHiddenDuplicatesAllComeOut(t *testing.T) {
	defer failOnPanic(t)
	heap := &Heap{}
	for _, value := range []int{3, 1, 3, 1} {
		heap.Push(value)
	}
	if got := heap.Drain(); !reflect.DeepEqual(got, []int{1, 1, 3, 3}) {
		t.Fatalf("Drain() = %v, want [1 1 3 3]", got)
	}
}

func TestHiddenNegativeValues(t *testing.T) {
	defer failOnPanic(t)
	heap := &Heap{}
	heap.Push(0)
	heap.Push(-5)
	heap.Push(-1)
	if value, _ := heap.Pop(); value != -5 {
		t.Fatalf("Pop() = %d, want -5", value)
	}
}

func TestHiddenFromSliceHeapifies(t *testing.T) {
	defer failOnPanic(t)
	heap := FromSlice([]int{5, 9, 1, 7, 3, 8})
	if got := heap.Drain(); !reflect.DeepEqual(got, []int{1, 3, 5, 7, 8, 9}) {
		t.Fatalf("FromSlice(...).Drain() = %v", got)
	}
}

func TestHiddenFromSliceDoesNotMutateInput(t *testing.T) {
	defer failOnPanic(t)
	input := []int{4, 3, 2, 1}
	FromSlice(input).Drain()
	if !reflect.DeepEqual(input, []int{4, 3, 2, 1}) {
		t.Fatalf("caller's slice changed to %v", input)
	}
}

func TestHiddenLenAfterPops(t *testing.T) {
	defer failOnPanic(t)
	heap := FromSlice([]int{1, 2, 3})
	heap.Pop()
	if heap.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", heap.Len())
	}
}

func TestHiddenInterleavedPushPop(t *testing.T) {
	defer failOnPanic(t)
	heap := &Heap{}
	heap.Push(10)
	heap.Push(20)
	first, _ := heap.Pop()
	heap.Push(5)
	second, _ := heap.Pop()
	third, _ := heap.Pop()
	if first != 10 || second != 5 || third != 20 {
		t.Fatalf("got %d %d %d, want 10 5 20", first, second, third)
	}
}

func TestHiddenSingleElement(t *testing.T) {
	defer failOnPanic(t)
	heap := FromSlice([]int{42})
	value, ok := heap.Pop()
	if !ok || value != 42 || heap.Len() != 0 {
		t.Fatalf("Pop() = %d, %v with Len %d", value, ok, heap.Len())
	}
}

func TestHiddenRightChildSmaller(t *testing.T) {
	defer failOnPanic(t)
	heap := FromSlice([]int{1, 5, 2})
	heap.Pop()
	if value, _ := heap.Peek(); value != 2 {
		t.Fatalf("Peek() = %d, want 2 (the right child)", value)
	}
}
