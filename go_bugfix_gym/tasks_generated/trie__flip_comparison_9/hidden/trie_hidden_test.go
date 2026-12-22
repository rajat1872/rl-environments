package trie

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

func TestHiddenPrefixIsNotAWord(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("cart")
	if trie.Contains("car") {
		t.Fatalf("Contains(car) = true, only cart was inserted")
	}
}

func TestHiddenInsertDuplicateReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("go")
	if trie.Insert("go") {
		t.Fatalf("second Insert(go) = true, want false")
	}
}

func TestHiddenLenIgnoresDuplicates(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("a")
	trie.Insert("b")
	trie.Insert("a")
	if trie.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", trie.Len())
	}
}

func TestHiddenCountPrefixCountsWords(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	for _, word := range []string{"car", "cart", "care", "dog"} {
		trie.Insert(word)
	}
	if got := trie.CountPrefix("car"); got != 3 {
		t.Fatalf("CountPrefix(car) = %d, want 3", got)
	}
}

func TestHiddenCountPrefixMissingIsZero(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("car")
	if got := trie.CountPrefix("x"); got != 0 {
		t.Fatalf("CountPrefix(x) = %d, want 0", got)
	}
}

func TestHiddenDeleteLongerKeepsShorter(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("car")
	trie.Insert("cart")
	trie.Delete("cart")
	if !trie.Contains("car") || trie.Contains("cart") {
		t.Fatalf("after Delete(cart): car=%v cart=%v; want true false", trie.Contains("car"), trie.Contains("cart"))
	}
}

func TestHiddenDeleteShorterKeepsLonger(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("car")
	trie.Insert("cart")
	trie.Delete("car")
	if trie.Contains("car") || !trie.Contains("cart") {
		t.Fatalf("after Delete(car): car=%v cart=%v; want false true", trie.Contains("car"), trie.Contains("cart"))
	}
}

func TestHiddenDeleteMissingReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("cart")
	if trie.Delete("car") {
		t.Fatalf("Delete(car) = true, car was never inserted")
	}
}

func TestHiddenDeleteUpdatesLen(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("ab")
	trie.Insert("cd")
	trie.Delete("ab")
	if trie.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", trie.Len())
	}
}

func TestHiddenDeleteUpdatesPrefixCount(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("tea")
	trie.Insert("ten")
	trie.Delete("tea")
	if got := trie.CountPrefix("te"); got != 1 {
		t.Fatalf("CountPrefix(te) = %d, want 1", got)
	}
}

func TestHiddenWithPrefixSorted(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	for _, word := range []string{"tent", "tea", "ten", "to"} {
		trie.Insert(word)
	}
	if got := trie.WithPrefix("te"); !reflect.DeepEqual(got, []string{"tea", "ten", "tent"}) {
		t.Fatalf("WithPrefix(te) = %v", got)
	}
}

func TestHiddenWithPrefixNoMatchIsEmpty(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("tea")
	if got := trie.WithPrefix("z"); got == nil || len(got) != 0 {
		t.Fatalf("WithPrefix(z) = %#v, want empty non-nil", got)
	}
}

func TestHiddenUnicodeWords(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("café")
	if !trie.Contains("café") || trie.Contains("cafe") {
		t.Fatalf("unicode word not stored exactly")
	}
}

func TestHiddenEmptyStringIsAWord(t *testing.T) {
	defer failOnPanic(t)
	trie := New()
	trie.Insert("")
	if !trie.Contains("") || trie.Len() != 1 {
		t.Fatalf("empty word: Contains=%v Len=%d", trie.Contains(""), trie.Len())
	}
}
