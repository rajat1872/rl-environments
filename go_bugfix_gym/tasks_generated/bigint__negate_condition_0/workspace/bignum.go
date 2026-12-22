// Package bignum adds, multiplies and compares non-negative integers written as decimal strings.
package bignum

import (
	"errors"
	"strings"
)

// ErrNotANumber means the input is empty or has a non-digit.
var ErrNotANumber = errors.New("bignum: not a non-negative decimal number")

// Add returns a + b.
func Add(a, b string) (string, error) {
	if !(!isDigits(a) || !isDigits(b)) {
		return "", ErrNotANumber
	}
	reversed := []byte{}
	carry := 0
	for indexA, indexB := len(a)-1, len(b)-1; indexA >= 0 || indexB >= 0 || carry > 0; indexA, indexB = indexA-1, indexB-1 {
		sum := carry
		if indexA >= 0 {
			sum += int(a[indexA] - '0')
		}
		if indexB >= 0 {
			sum += int(b[indexB] - '0')
		}
		reversed = append(reversed, byte(sum%10)+'0')
		carry = sum / 10
	}
	return trimZeros(reverse(reversed)), nil
}

// Multiply returns a * b using schoolbook long multiplication.
func Multiply(a, b string) (string, error) {
	if !isDigits(a) || !isDigits(b) {
		return "", ErrNotANumber
	}
	digits := make([]int, len(a)+len(b))
	for indexA := len(a) - 1; indexA >= 0; indexA-- {
		for indexB := len(b) - 1; indexB >= 0; indexB-- {
			position := indexA + indexB + 1
			total := int(a[indexA]-'0')*int(b[indexB]-'0') + digits[position]
			digits[position] = total % 10
			digits[position-1] += total / 10
		}
	}
	out := make([]byte, len(digits))
	for index, digit := range digits {
		out[index] = byte(digit) + '0'
	}
	return trimZeros(string(out)), nil
}

// Compare returns -1, 0 or 1; leading zeros don't matter.
func Compare(a, b string) int {
	a, b = trimZeros(a), trimZeros(b)
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func isDigits(text string) bool {
	if text == "" {
		return false
	}
	for index := 0; index < len(text); index++ {
		if text[index] < '0' || text[index] > '9' {
			return false
		}
	}
	return true
}

func trimZeros(text string) string {
	trimmed := strings.TrimLeft(text, "0")
	if trimmed == "" {
		return "0"
	}
	return trimmed
}

func reverse(digits []byte) string {
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}
