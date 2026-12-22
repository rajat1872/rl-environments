package bitset

import "testing"

func TestAddThenHas(t *testing.T) {
	set := New(16)
	set.Add(3)
	if !set.Has(3) {
		t.Fatalf("Has(3) = false after Add(3)")
	}
}

func TestCountSmallSet(t *testing.T) {
	set := New(16)
	set.Add(1)
	set.Add(5)
	if set.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", set.Count())
	}
}
