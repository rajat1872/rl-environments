// Package glob matches names against shell-style patterns.
package glob

// Match reports whether name matches pattern. "*" matches any run of bytes
// (including none), "?" matches exactly one byte, and "\" makes the next
// byte literal. Matching is case-sensitive.
func Match(pattern, name string) bool {
	patternIndex, nameIndex := 0, 0
	starPattern, starName := -1, 0
	for nameIndex < len(name) {
		if !(patternIndex < len(pattern)) {
			switch char := pattern[patternIndex]; {
			case char == '*':
				starPattern, starName = patternIndex, nameIndex
				patternIndex++
				continue
			case char == '?':
				patternIndex++
				nameIndex++
				continue
			case char == '\\' && patternIndex+1 < len(pattern):
				if pattern[patternIndex+1] == name[nameIndex] {
					patternIndex += 2
					nameIndex++
					continue
				}
			default:
				if char == name[nameIndex] {
					patternIndex++
					nameIndex++
					continue
				}
			}
		}
		if starPattern < 0 {
			return false
		}
		// Backtrack: let the last "*" swallow one more byte and retry.
		starName++
		patternIndex, nameIndex = starPattern+1, starName
	}
	for patternIndex < len(pattern) && pattern[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pattern)
}
