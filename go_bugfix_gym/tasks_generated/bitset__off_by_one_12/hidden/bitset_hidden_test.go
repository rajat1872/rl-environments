package bitset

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

func TestHiddenEmptyHasNothing(t *testing.T) {
	defer failOnPanic(t)
	if New(8).Has(0) {
		t.Fatalf("Has(0) on empty set = true")
	}
}

func TestHiddenNegativeBitIgnored(t *testing.T) {
	defer failOnPanic(t)
	set := New(8)
	set.Add(-1)
	if set.Has(-1) || set.Count() != 0 {
		t.Fatalf("negative bit was stored")
	}
}

func TestHiddenAddGrowsPastInitialSize(t *testing.T) {
	defer failOnPanic(t)
	set := New(1)
	set.Add(200)
	if !set.Has(200) {
		t.Fatalf("Has(200) = false after Add(200) on a size-1 set")
	}
}

func TestHiddenHasBeyondSizeIsFalse(t *testing.T) {
	defer failOnPanic(t)
	if New(64).Has(1000) {
		t.Fatalf("Has(1000) = true on an empty set")
	}
}

func TestHiddenRemoveClearsOnlyThatBit(t *testing.T) {
	defer failOnPanic(t)
	set := New(8)
	set.Add(2)
	set.Add(3)
	set.Remove(2)
	if set.Has(2) || !set.Has(3) {
		t.Fatalf("after Remove(2): Has(2)=%v Has(3)=%v", set.Has(2), set.Has(3))
	}
}

func TestHiddenRemoveOutOfRangeIsNoop(t *testing.T) {
	defer failOnPanic(t)
	set := New(8)
	set.Add(1)
	set.Remove(500)
	if set.Count() != 1 {
		t.Fatalf("Count() = %d after removing an absent bit, want 1", set.Count())
	}
}

func TestHiddenWordBoundaryBits(t *testing.T) {
	defer failOnPanic(t)
	set := New(128)
	set.Add(63)
	set.Add(64)
	if !set.Has(63) || !set.Has(64) || set.Has(65) || set.Has(62) {
		t.Fatalf("bits around the word boundary are wrong: %v", set.Bits())
	}
}

func TestHiddenCountAcrossWords(t *testing.T) {
	defer failOnPanic(t)
	set := New(0)
	for _, bit := range []int{0, 63, 64, 127, 128} {
		set.Add(bit)
	}
	if set.Count() != 5 {
		t.Fatalf("Count() = %d, want 5", set.Count())
	}
}

func TestHiddenAddTwiceCountsOnce(t *testing.T) {
	defer failOnPanic(t)
	set := New(8)
	set.Add(4)
	set.Add(4)
	if set.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", set.Count())
	}
}

func TestHiddenUnionDifferentLengths(t *testing.T) {
	defer failOnPanic(t)
	small, large := New(8), New(8)
	small.Add(1)
	large.Add(1)
	large.Add(130)
	if got := small.Union(large).Bits(); !reflect.DeepEqual(got, []int{1, 130}) {
		t.Fatalf("Union().Bits() = %v, want [1 130]", got)
	}
}

func TestHiddenUnionLeavesInputsAlone(t *testing.T) {
	defer failOnPanic(t)
	left, right := New(8), New(8)
	left.Add(1)
	right.Add(2)
	left.Union(right)
	if left.Has(2) {
		t.Fatalf("Union changed its receiver")
	}
}

func TestHiddenIntersectKeepsCommonOnly(t *testing.T) {
	defer failOnPanic(t)
	left, right := New(8), New(8)
	for _, bit := range []int{1, 2, 70} {
		left.Add(bit)
	}
	right.Add(2)
	right.Add(3)
	if got := left.Intersect(right).Bits(); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("Intersect().Bits() = %v, want [2]", got)
	}
}

func TestHiddenBitsAscending(t *testing.T) {
	defer failOnPanic(t)
	set := New(0)
	for _, bit := range []int{65, 0, 7} {
		set.Add(bit)
	}
	if got := set.Bits(); !reflect.DeepEqual(got, []int{0, 7, 65}) {
		t.Fatalf("Bits() = %v, want [0 7 65]", got)
	}
}
