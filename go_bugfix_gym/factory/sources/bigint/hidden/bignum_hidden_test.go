package bignum

import (
	"errors"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenAddCarryChain(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Add("999", "1"); got != "1000" {
		t.Fatalf("Add(999, 1) = %q, want 1000", got)
	}
}

func TestHiddenAddDifferentLengths(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Add("5", "12345"); got != "12350" {
		t.Fatalf("Add(5, 12345) = %q, want 12350", got)
	}
}

func TestHiddenAddZeros(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Add("0", "0"); got != "0" {
		t.Fatalf("Add(0, 0) = %q, want 0", got)
	}
}

func TestHiddenAddTrimsLeadingZeros(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Add("0007", "0003"); got != "10" {
		t.Fatalf("Add(0007, 0003) = %q, want 10", got)
	}
}

func TestHiddenAddBeyondUint64(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Add("18446744073709551615", "18446744073709551615"); got != "36893488147419103230" {
		t.Fatalf("Add(max uint64 twice) = %q", got)
	}
}

func TestHiddenAddRejectsNonDigit(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Add("12a", "1"); !errors.Is(err, ErrNotANumber) {
		t.Fatalf("Add(12a, 1) err = %v", err)
	}
}

func TestHiddenRejectsEmpty(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Multiply("", "5"); !errors.Is(err, ErrNotANumber) {
		t.Fatalf("Multiply(\"\", 5) err = %v", err)
	}
}

func TestHiddenMultiplyByZero(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Multiply("98765", "0"); got != "0" {
		t.Fatalf("Multiply(98765, 0) = %q, want 0", got)
	}
}

func TestHiddenMultiplyCarries(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Multiply("99", "99"); got != "9801" {
		t.Fatalf("Multiply(99, 99) = %q, want 9801", got)
	}
}

func TestHiddenMultiplyLarge(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Multiply("123456789", "987654321"); got != "121932631112635269" {
		t.Fatalf("Multiply = %q, want 121932631112635269", got)
	}
}

func TestHiddenMultiplyByOne(t *testing.T) {
	defer failOnPanic(t)
	if got, _ := Multiply("1", "4567"); got != "4567" {
		t.Fatalf("Multiply(1, 4567) = %q", got)
	}
}

func TestHiddenCompareByLength(t *testing.T) {
	defer failOnPanic(t)
	if Compare("99", "100") != -1 || Compare("100", "99") != 1 {
		t.Fatalf("Compare(99, 100) = %d, Compare(100, 99) = %d", Compare("99", "100"), Compare("100", "99"))
	}
}

func TestHiddenCompareSameLength(t *testing.T) {
	defer failOnPanic(t)
	if Compare("123", "124") != -1 {
		t.Fatalf("Compare(123, 124) = %d, want -1", Compare("123", "124"))
	}
}

func TestHiddenCompareIgnoresLeadingZeros(t *testing.T) {
	defer failOnPanic(t)
	if Compare("0042", "42") != 0 {
		t.Fatalf("Compare(0042, 42) = %d, want 0", Compare("0042", "42"))
	}
}
