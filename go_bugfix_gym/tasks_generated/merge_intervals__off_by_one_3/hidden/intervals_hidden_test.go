package intervals

import (
	"reflect"
	"testing"
)

func TestHiddenUnsortedInput(t *testing.T) {
	got := Merge([]Slot{{300, 330}, {10, 20}, {15, 40}, {320, 400}})
	want := []Slot{{10, 40}, {300, 400}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}
}

func TestHiddenTouchingSlots(t *testing.T) {
	got := Merge([]Slot{{50, 60}, {0, 50}, {61, 70}})
	want := []Slot{{0, 60}, {61, 70}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}
}

// Merge must not reorder the caller's slice behind their back.
func TestHiddenInputNotMutated(t *testing.T) {
	input := []Slot{{5, 6}, {1, 2}}
	Merge(input)
	if !reflect.DeepEqual(input, []Slot{{5, 6}, {1, 2}}) {
		t.Fatalf("input was mutated to %v", input)
	}
}
