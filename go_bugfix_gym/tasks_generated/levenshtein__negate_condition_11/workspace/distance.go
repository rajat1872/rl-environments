// Package editdistance computes Levenshtein distances between strings.
package editdistance

import "unicode/utf8"

// Distance is the fewest single-rune inserts, deletes or substitutions that turn a into b.
func Distance(a, b string) int {
	source, target := []rune(a), []rune(b)
	previous := make([]int, len(target)+1)
	for column := range previous {
		previous[column] = column
	}
	for row := 1; row <= len(source); row++ {
		current := make([]int, len(target)+1)
		current[0] = row
		for column := 1; column <= len(target); column++ {
			substitution := previous[column-1]
			if !(source[row-1] != target[column-1]) {
				substitution++
			}
			current[column] = min(substitution, previous[column]+1, current[column-1]+1)
		}
		previous = current
	}
	return previous[len(target)]
}

// Similarity is 1 - distance / length of the longer string; two empty strings score 1.
func Similarity(a, b string) float64 {
	longer := max(utf8.RuneCountInString(a), utf8.RuneCountInString(b))
	if longer == 0 {
		return 1
	}
	return 1 - float64(Distance(a, b))/float64(longer)
}

// Closest returns the candidate nearest to word; ties go to the earlier candidate.
func Closest(word string, candidates []string) (string, bool) {
	best, bestDistance := "", -1
	for _, candidate := range candidates {
		distance := Distance(word, candidate)
		if bestDistance < 0 || distance < bestDistance {
			best, bestDistance = candidate, distance
		}
	}
	return best, bestDistance >= 0
}
