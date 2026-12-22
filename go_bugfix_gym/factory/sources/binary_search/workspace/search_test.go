package search

import "testing"

func TestContainsPresent(t *testing.T) {
	if !Contains([]int{1, 3, 5, 7}, 5) {
		t.Fatalf("Contains(5) = false")
	}
}

func TestLowerBoundMiddle(t *testing.T) {
	if got := LowerBound([]int{10, 20, 30}, 20); got != 1 {
		t.Fatalf("LowerBound(20) = %d, want 1", got)
	}
}
