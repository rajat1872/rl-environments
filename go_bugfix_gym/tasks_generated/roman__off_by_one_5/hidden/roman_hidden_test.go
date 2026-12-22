package roman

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

func expectRoman(t *testing.T, number int, want string) {
	t.Helper()
	if got, err := ToRoman(number); err != nil || got != want {
		t.Fatalf("ToRoman(%d) = %q, %v; want %q", number, got, err, want)
	}
}

func TestHiddenFourIsIV(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 4, "IV")
}

func TestHiddenNineIsIX(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 9, "IX")
}

func TestHiddenFortyIsXL(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 40, "XL")
}

func TestHiddenNinetyIsXC(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 90, "XC")
}

func TestHiddenFourHundredIsCD(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 400, "CD")
}

func TestHiddenNineHundredIsCM(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 900, "CM")
}

func TestHiddenLargestNumber(t *testing.T) {
	defer failOnPanic(t)
	expectRoman(t, 3999, "MMMCMXCIX")
}

func TestHiddenZeroOutOfRange(t *testing.T) {
	defer failOnPanic(t)
	if _, err := ToRoman(0); !errors.Is(err, ErrRange) {
		t.Fatalf("ToRoman(0) err = %v", err)
	}
}

func TestHiddenFourThousandOutOfRange(t *testing.T) {
	defer failOnPanic(t)
	if _, err := ToRoman(4000); !errors.Is(err, ErrRange) {
		t.Fatalf("ToRoman(4000) err = %v", err)
	}
}

func TestHiddenParseSubtractivePairs(t *testing.T) {
	defer failOnPanic(t)
	if got, err := FromRoman("MCMXCIV"); err != nil || got != 1994 {
		t.Fatalf("FromRoman(MCMXCIV) = %d, %v", got, err)
	}
}

func TestHiddenRejectsLowercase(t *testing.T) {
	defer failOnPanic(t)
	if _, err := FromRoman("xiv"); !errors.Is(err, ErrSyntax) {
		t.Fatalf("FromRoman(xiv) err = %v", err)
	}
}

func TestHiddenRejectsFourInARow(t *testing.T) {
	defer failOnPanic(t)
	if _, err := FromRoman("IIII"); !errors.Is(err, ErrSyntax) {
		t.Fatalf("FromRoman(IIII) err = %v", err)
	}
}

func TestHiddenRejectsNonCanonicalSubtraction(t *testing.T) {
	defer failOnPanic(t)
	if _, err := FromRoman("IC"); !errors.Is(err, ErrSyntax) {
		t.Fatalf("FromRoman(IC) err = %v", err)
	}
}

func TestHiddenRejectsEmpty(t *testing.T) {
	defer failOnPanic(t)
	if _, err := FromRoman(""); !errors.Is(err, ErrSyntax) {
		t.Fatalf("FromRoman(\"\") err = %v", err)
	}
}

func TestHiddenRoundTripAll(t *testing.T) {
	defer failOnPanic(t)
	for number := 1; number <= 3999; number++ {
		text, _ := ToRoman(number)
		if back, err := FromRoman(text); err != nil || back != number {
			t.Fatalf("FromRoman(ToRoman(%d)=%q) = %d, %v", number, text, back, err)
		}
	}
}
