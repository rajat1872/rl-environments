package wordfreq

import "testing"

func TestMostFrequentFirst(t *testing.T) {
	got := Top("go go rust", 1)
	if len(got) != 1 || got[0] != (WordCount{"go", 2}) {
		t.Fatalf("Top = %v, want [{go 2}]", got)
	}
}

func TestReturnsAtMostK(t *testing.T) {
	if got := Top("a b c d", 2); len(got) != 2 {
		t.Fatalf("len(Top(..., 2)) = %d", len(got))
	}
}
