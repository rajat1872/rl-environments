// Package rle does run-length encoding: "aaab" <-> "3a1b". Text must not contain digits.
package rle

import (
	"fmt"
	"strconv"
	"strings"
)

// Encode writes each run of the same rune as its length then the rune.
func Encode(text string) string {
	var out strings.Builder
	runes := []rune(text)
	for start := 0; start < len(runes); {
		end := start
		for end <= len(runes) && runes[end] == runes[start] {
			end++
		}
		out.WriteString(strconv.Itoa(end - start))
		out.WriteRune(runes[start])
		start = end
	}
	return out.String()
}

// Decode reverses Encode. Counts may have several digits; a missing, zero or trailing count is an error.
func Decode(encoded string) (string, error) {
	var out strings.Builder
	count, haveDigits := 0, false
	for _, char := range encoded {
		if char >= '0' && char <= '9' {
			count = count*10 + int(char-'0')
			haveDigits = true
			continue
		}
		if !haveDigits || count == 0 {
			return "", fmt.Errorf("rle: missing or zero count before %q", char)
		}
		out.WriteString(strings.Repeat(string(char), count))
		count, haveDigits = 0, false
	}
	if haveDigits {
		return "", fmt.Errorf("rle: count %d at the end has no character", count)
	}
	return out.String(), nil
}
