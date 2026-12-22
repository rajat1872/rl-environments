package search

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

var withDuplicates = []int{1, 2, 2, 2, 5, 8}

func TestHiddenLowerBoundEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := LowerBound(nil, 3); got != 0 {
		t.Fatalf("LowerBound(nil) = %d, want 0", got)
	}
}

func TestHiddenLowerBoundBeforeAll(t *testing.T) {
	defer failOnPanic(t)
	if got := LowerBound(withDuplicates, -10); got != 0 {
		t.Fatalf("LowerBound(-10) = %d, want 0", got)
	}
}

func TestHiddenLowerBoundAfterAll(t *testing.T) {
	defer failOnPanic(t)
	if got := LowerBound(withDuplicates, 99); got != 6 {
		t.Fatalf("LowerBound(99) = %d, want 6", got)
	}
}

func TestHiddenLowerBoundFirstDuplicate(t *testing.T) {
	defer failOnPanic(t)
	if got := LowerBound(withDuplicates, 2); got != 1 {
		t.Fatalf("LowerBound(2) = %d, want 1", got)
	}
}

func TestHiddenLowerBoundMissingValue(t *testing.T) {
	defer failOnPanic(t)
	if got := LowerBound(withDuplicates, 6); got != 5 {
		t.Fatalf("LowerBound(6) = %d, want 5", got)
	}
}

func TestHiddenUpperBoundPastDuplicates(t *testing.T) {
	defer failOnPanic(t)
	if got := UpperBound(withDuplicates, 2); got != 4 {
		t.Fatalf("UpperBound(2) = %d, want 4", got)
	}
}

func TestHiddenUpperBoundLastElement(t *testing.T) {
	defer failOnPanic(t)
	if got := UpperBound(withDuplicates, 8); got != 6 {
		t.Fatalf("UpperBound(8) = %d, want 6", got)
	}
}

func TestHiddenUpperBoundBeforeAll(t *testing.T) {
	defer failOnPanic(t)
	if got := UpperBound(withDuplicates, 0); got != 0 {
		t.Fatalf("UpperBound(0) = %d, want 0", got)
	}
}

func TestHiddenContainsAbsentBetween(t *testing.T) {
	defer failOnPanic(t)
	if Contains(withDuplicates, 4) {
		t.Fatalf("Contains(4) = true")
	}
}

func TestHiddenContainsPastEnd(t *testing.T) {
	defer failOnPanic(t)
	if Contains(withDuplicates, 9) {
		t.Fatalf("Contains(9) = true")
	}
}

func TestHiddenContainsFirstAndLast(t *testing.T) {
	defer failOnPanic(t)
	if !Contains(withDuplicates, 1) || !Contains(withDuplicates, 8) {
		t.Fatalf("Contains(1) = %v, Contains(8) = %v", Contains(withDuplicates, 1), Contains(withDuplicates, 8))
	}
}

func TestHiddenCountInRangeInclusive(t *testing.T) {
	defer failOnPanic(t)
	if got := CountInRange(withDuplicates, 2, 5); got != 4 {
		t.Fatalf("CountInRange(2, 5) = %d, want 4", got)
	}
}

func TestHiddenCountInRangeReversedIsZero(t *testing.T) {
	defer failOnPanic(t)
	if got := CountInRange(withDuplicates, 5, 2); got != 0 {
		t.Fatalf("CountInRange(5, 2) = %d, want 0", got)
	}
}

func TestHiddenInsertKeepsOrder(t *testing.T) {
	defer failOnPanic(t)
	if got := Insert([]int{1, 4, 9}, 5); !reflect.DeepEqual(got, []int{1, 4, 5, 9}) {
		t.Fatalf("Insert(5) = %v", got)
	}
}

func TestHiddenInsertDoesNotMutateInput(t *testing.T) {
	defer failOnPanic(t)
	input := make([]int, 3, 10)
	copy(input, []int{1, 4, 9})
	Insert(input, 2)
	if !reflect.DeepEqual(input, []int{1, 4, 9}) || input[:4][3] != 0 {
		t.Fatalf("Insert changed the caller's slice: %v", input[:4])
	}
}
