package trie

import "testing"

func TestInsertThenContains(t *testing.T) {
	trie := New()
	trie.Insert("cat")
	if !trie.Contains("cat") {
		t.Fatalf("Contains(cat) = false after Insert")
	}
}

func TestMissingWordNotContained(t *testing.T) {
	trie := New()
	trie.Insert("cat")
	if trie.Contains("dog") {
		t.Fatalf("Contains(dog) = true, never inserted")
	}
}
