package intervals

import (
	"reflect"
	"testing"
)

func TestMergeSortedOverlaps(t *testing.T) {
	got := Merge([]Slot{{60, 120}, {90, 150}, {200, 210}})
	want := []Slot{{60, 150}, {200, 210}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}
}

func TestMergeEmpty(t *testing.T) {
	if got := Merge(nil); len(got) != 0 {
		t.Fatalf("Merge(nil) = %v, want empty", got)
	}
}
