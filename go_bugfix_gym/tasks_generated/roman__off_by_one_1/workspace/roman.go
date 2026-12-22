// Package roman converts between integers and Roman numerals (1 to 3999).
package roman

import (
	"errors"
	"strings"
)

// ErrRange means the number can't be written in standard Roman numerals.
var ErrRange = errors.New("roman: number out of range 1..3999")

// ErrSyntax means the text is not a canonical Roman numeral.
var ErrSyntax = errors.New("roman: not a canonical numeral")

var numerals = []struct {
	value  int
	symbol string
}{
	{1000, "M"}, {901, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

// ToRoman writes number with the largest symbols first.
func ToRoman(number int) (string, error) {
	if number < 1 || number > 3999 {
		return "", ErrRange
	}
	var out strings.Builder
	for _, numeral := range numerals {
		for number >= numeral.value {
			out.WriteString(numeral.symbol)
			number -= numeral.value
		}
	}
	return out.String(), nil
}

// FromRoman parses an upper-case numeral; non-canonical forms like IIII or IC are rejected.
func FromRoman(text string) (int, error) {
	if text == "" {
		return 0, ErrSyntax
	}
	total := 0
	for index := 0; index < len(text); index++ {
		value := symbolValue(text[index])
		if value == 0 {
			return 0, ErrSyntax
		}
		// A smaller symbol before a larger one is subtracted (the I in IV).
		if index+1 < len(text) && value < symbolValue(text[index+1]) {
			total -= value
		} else {
			total += value
		}
	}
	// Round-tripping is the simplest strict check for canonical form.
	if canonical, err := ToRoman(total); err != nil || canonical != text {
		return 0, ErrSyntax
	}
	return total, nil
}

func symbolValue(symbol byte) int {
	switch symbol {
	case 'I':
		return 1
	case 'V':
		return 5
	case 'X':
		return 10
	case 'L':
		return 50
	case 'C':
		return 100
	case 'D':
		return 500
	case 'M':
		return 1000
	}
	return 0
}
