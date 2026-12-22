package wordfreq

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

func TestHiddenCaseInsensitive(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("Go GO go", 5); !reflect.DeepEqual(got, []WordCount{{"go", 3}}) {
		t.Fatalf("Top = %v", got)
	}
}

func TestHiddenPunctuationSeparates(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("stop,stop.stop!", 5); !reflect.DeepEqual(got, []WordCount{{"stop", 3}}) {
		t.Fatalf("Top = %v", got)
	}
}

func TestHiddenApostropheStaysInWord(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("don't don't", 5); !reflect.DeepEqual(got, []WordCount{{"don't", 2}}) {
		t.Fatalf("Top = %v", got)
	}
}

func TestHiddenDigitsSeparate(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("a1a2a", 5); !reflect.DeepEqual(got, []WordCount{{"a", 3}}) {
		t.Fatalf("Top = %v", got)
	}
}

func TestHiddenTiesAlphabetical(t *testing.T) {
	defer failOnPanic(t)
	want := []WordCount{{"apple", 1}, {"mango", 1}, {"zebra", 1}}
	if got := Top("zebra apple mango", 5); !reflect.DeepEqual(got, want) {
		t.Fatalf("Top = %v, want %v", got, want)
	}
}

func TestHiddenCountBeatsAlphabet(t *testing.T) {
	defer failOnPanic(t)
	want := []WordCount{{"zed", 2}, {"abe", 1}}
	if got := Top("abe zed zed", 5); !reflect.DeepEqual(got, want) {
		t.Fatalf("Top = %v, want %v", got, want)
	}
}

func TestHiddenTruncatesAfterSorting(t *testing.T) {
	defer failOnPanic(t)
	want := []WordCount{{"c", 3}, {"b", 2}}
	if got := Top("a b b c c c", 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("Top(k=2) = %v, want %v", got, want)
	}
}

func TestHiddenKLargerThanDistinctWords(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("one two", 10); len(got) != 2 {
		t.Fatalf("Top(k=10) returned %d words, want 2", len(got))
	}
}

func TestHiddenKEqualToDistinctWords(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("one two two", 2); len(got) != 2 {
		t.Fatalf("Top(k=2) returned %d words, want 2", len(got))
	}
}

func TestHiddenKZeroIsEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("a b", 0); got == nil || len(got) != 0 {
		t.Fatalf("Top(k=0) = %#v, want empty non-nil", got)
	}
}

func TestHiddenNegativeKIsEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("a b", -1); len(got) != 0 {
		t.Fatalf("Top(k=-1) = %v, want empty", got)
	}
}

func TestHiddenEmptyText(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("  ,. ", 3); got == nil || len(got) != 0 {
		t.Fatalf("Top(no words) = %#v, want empty non-nil", got)
	}
}

func TestHiddenUnicodeLetters(t *testing.T) {
	defer failOnPanic(t)
	if got := Top("Café café", 1); !reflect.DeepEqual(got, []WordCount{{"café", 2}}) {
		t.Fatalf("Top = %v", got)
	}
}
