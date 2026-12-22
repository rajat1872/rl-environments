package editdistance

import "testing"

func TestIdenticalIsZero(t *testing.T) {
	if got := Distance("gopher", "gopher"); got != 0 {
		t.Fatalf("Distance = %d, want 0", got)
	}
}

func TestKittenSitting(t *testing.T) {
	if got := Distance("kitten", "sitting"); got != 3 {
		t.Fatalf("Distance(kitten, sitting) = %d, want 3", got)
	}
}
