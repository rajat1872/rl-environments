package editdistance

import "testing"

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenEmptyToWord(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("", "abc"); got != 3 {
		t.Fatalf("Distance(\"\", abc) = %d, want 3", got)
	}
}

func TestHiddenWordToEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("abcd", ""); got != 4 {
		t.Fatalf("Distance(abcd, \"\") = %d, want 4", got)
	}
}

func TestHiddenSingleSubstitution(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("cat", "cut"); got != 1 {
		t.Fatalf("Distance(cat, cut) = %d, want 1", got)
	}
}

func TestHiddenSingleInsertion(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("cat", "cart"); got != 1 {
		t.Fatalf("Distance(cat, cart) = %d, want 1", got)
	}
}

func TestHiddenSingleDeletion(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("chart", "cart"); got != 1 {
		t.Fatalf("Distance(chart, cart) = %d, want 1", got)
	}
}

func TestHiddenSymmetric(t *testing.T) {
	defer failOnPanic(t)
	if Distance("flaw", "lawn") != Distance("lawn", "flaw") || Distance("flaw", "lawn") != 2 {
		t.Fatalf("Distance(flaw, lawn) = %d, reverse = %d; want 2 both ways", Distance("flaw", "lawn"), Distance("lawn", "flaw"))
	}
}

func TestHiddenCompletelyDifferent(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("abc", "xyz"); got != 3 {
		t.Fatalf("Distance(abc, xyz) = %d, want 3", got)
	}
}

func TestHiddenCountsRunesNotBytes(t *testing.T) {
	defer failOnPanic(t)
	if got := Distance("café", "cafe"); got != 1 {
		t.Fatalf("Distance(café, cafe) = %d, want 1", got)
	}
}

func TestHiddenSimilarityOfEmptyStringsIsOne(t *testing.T) {
	defer failOnPanic(t)
	if got := Similarity("", ""); got != 1 {
		t.Fatalf("Similarity(\"\", \"\") = %v, want 1", got)
	}
}

func TestHiddenSimilarityHalf(t *testing.T) {
	defer failOnPanic(t)
	if got := Similarity("abcd", "abxy"); got != 0.5 {
		t.Fatalf("Similarity(abcd, abxy) = %v, want 0.5", got)
	}
}

func TestHiddenSimilarityUsesLongerLength(t *testing.T) {
	defer failOnPanic(t)
	if got := Similarity("ab", "abcd"); got != 0.5 {
		t.Fatalf("Similarity(ab, abcd) = %v, want 0.5", got)
	}
}

func TestHiddenClosestPicksNearest(t *testing.T) {
	defer failOnPanic(t)
	if got, ok := Closest("gopher", []string{"rust", "gophers", "go"}); !ok || got != "gophers" {
		t.Fatalf("Closest = %q, %v; want gophers", got, ok)
	}
}

func TestHiddenClosestTieKeepsFirst(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Closest("cat", []string{"bat", "hat"}); got != "bat" {
		t.Fatalf("Closest tie = %q, want the first, bat", got)
	}
}

func TestHiddenClosestEmptyList(t *testing.T) {
	defer failOnPanic(t)
	if got, ok := Closest("cat", nil); ok || got != "" {
		t.Fatalf("Closest(nil) = %q, %v; want \"\", false", got, ok)
	}
}
