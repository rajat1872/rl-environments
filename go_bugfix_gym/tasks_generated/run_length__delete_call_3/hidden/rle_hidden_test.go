package rle

import (
	"strings"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenEncodeEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode(""); got != "" {
		t.Fatalf("Encode(\"\") = %q", got)
	}
}

func TestHiddenEncodeSingleRune(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode("z"); got != "1z" {
		t.Fatalf("Encode(z) = %q, want 1z", got)
	}
}

func TestHiddenEncodeLongRunHasTwoDigits(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode(strings.Repeat("x", 12)); got != "12x" {
		t.Fatalf("Encode(12 x) = %q, want 12x", got)
	}
}

func TestHiddenEncodeAlternating(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode("abab"); got != "1a1b1a1b" {
		t.Fatalf("Encode(abab) = %q", got)
	}
}

func TestHiddenEncodeRunes(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode("ééa"); got != "2é1a" {
		t.Fatalf("Encode(ééa) = %q, want 2é1a", got)
	}
}

func TestHiddenEncodeLastRunKept(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode("abb"); got != "1a2b" {
		t.Fatalf("Encode(abb) = %q, want 1a2b", got)
	}
}

func TestHiddenDecodeEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Decode(""); err != nil || got != "" {
		t.Fatalf("Decode(\"\") = %q, %v", got, err)
	}
}

func TestHiddenDecodeMultiDigitCount(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Decode("10a2b"); err != nil || got != "aaaaaaaaaabb" {
		t.Fatalf("Decode(10a2b) = %q, %v", got, err)
	}
}

func TestHiddenDecodeMissingCountErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Decode("a"); err == nil {
		t.Fatalf("Decode(a) should fail: no count")
	}
}

func TestHiddenDecodeZeroCountErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Decode("0a"); err == nil {
		t.Fatalf("Decode(0a) should fail: zero count")
	}
}

func TestHiddenDecodeTrailingCountErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Decode("2a3"); err == nil {
		t.Fatalf("Decode(2a3) should fail: trailing count")
	}
}

func TestHiddenDecodeCountResetsBetweenRuns(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Decode("2a1b"); err != nil || got != "aab" {
		t.Fatalf("Decode(2a1b) = %q, %v; want aab", got, err)
	}
}

func TestHiddenRoundTrip(t *testing.T) {
	defer failOnPanic(t)
	for _, text := range []string{"hello", "aaaaaaaaaaaaaaab", "  x  ", "ünïcödé"} {
		if got, err := Decode(Encode(text)); err != nil || got != text {
			t.Fatalf("round trip of %q = %q, %v", text, got, err)
		}
	}
}
