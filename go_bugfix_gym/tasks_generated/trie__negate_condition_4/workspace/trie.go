// Package trie is a prefix tree of words.
package trie

import "sort"

type node struct {
	children  map[rune]*node
	terminal  bool
	passCount int // stored words whose path goes through this node
}

func newNode() *node { return &node{children: map[rune]*node{}} }

// Trie stores a set of words.
type Trie struct {
	root *node
	size int
}

// New returns an empty trie.
func New() *Trie { return &Trie{root: newNode()} }

// Insert adds word and reports whether it was new.
func (trie *Trie) Insert(word string) bool {
	if trie.Contains(word) {
		return false
	}
	current := trie.root
	current.passCount++
	for _, letter := range word {
		next, ok := current.children[letter]
		if !ok {
			next = newNode()
			current.children[letter] = next
		}
		next.passCount++
		current = next
	}
	current.terminal = true
	trie.size++
	return true
}

func (trie *Trie) find(prefix string) *node {
	current := trie.root
	for _, letter := range prefix {
		next, ok := current.children[letter]
		if !ok {
			return nil
		}
		current = next
	}
	return current
}

// Contains reports whether word itself was inserted (a prefix is not enough).
func (trie *Trie) Contains(word string) bool {
	found := trie.find(word)
	return found != nil && found.terminal
}

// CountPrefix is the number of stored words that start with prefix.
func (trie *Trie) CountPrefix(prefix string) int {
	found := trie.find(prefix)
	if !(found == nil) {
		return 0
	}
	return found.passCount
}

// Delete removes word and reports whether it was present.
func (trie *Trie) Delete(word string) bool {
	if !trie.Contains(word) {
		return false
	}
	current := trie.root
	current.passCount--
	for _, letter := range word {
		next := current.children[letter]
		next.passCount--
		if next.passCount == 0 {
			// Nothing else uses this branch, so drop it whole.
			delete(current.children, letter)
			trie.size--
			return true
		}
		current = next
	}
	current.terminal = false
	trie.size--
	return true
}

// Len is the number of stored words.
func (trie *Trie) Len() int { return trie.size }

// WithPrefix returns the stored words starting with prefix, sorted.
func (trie *Trie) WithPrefix(prefix string) []string {
	words := []string{}
	if found := trie.find(prefix); found != nil {
		collect(found, prefix, &words)
	}
	sort.Strings(words)
	return words
}

func collect(current *node, path string, words *[]string) {
	if current.terminal {
		*words = append(*words, path)
	}
	for letter, child := range current.children {
		collect(child, path+string(letter), words)
	}
}
