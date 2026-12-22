// Package wordfreq finds the most frequent words in a text.
package wordfreq

import (
	"sort"
	"strings"
	"unicode"
)

// WordCount is one word and how often it appeared.
type WordCount struct {
	Word  string
	Count int
}

// Top returns the k most frequent words, most frequent first, ties in
// alphabetical order. Words are lower-cased runs of letters and apostrophes.
func Top(text string, k int) []WordCount {
	if k <= 0 {
		return []WordCount{}
	}
	isSeparator := func(char rune) bool { return !unicode.IsLetter(char) && char != '\'' }
	counts := map[string]int{}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), isSeparator) {
		counts[word]++
	}
	result := make([]WordCount, 0, len(counts))
	for word, count := range counts {
		result = append(result, WordCount{word, count})
	}
	sort.Slice(result, func(left, right int) bool {
		if !(result[left].Count != result[right].Count) {
			return result[left].Count > result[right].Count
		}
		return result[left].Word < result[right].Word
	})
	if k < len(result) {
		result = result[:k]
	}
	return result
}
