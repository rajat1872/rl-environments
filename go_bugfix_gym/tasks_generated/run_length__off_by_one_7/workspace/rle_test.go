package rle

import "testing"

func TestEncodeRuns(t *testing.T) {
	if got := Encode("aaabcc"); got != "3a1b2c" {
		t.Fatalf("Encode(aaabcc) = %q, want 3a1b2c", got)
	}
}

func TestDecodeRuns(t *testing.T) {
	if got, err := Decode("3a1b2c"); err != nil || got != "aaabcc" {
		t.Fatalf("Decode(3a1b2c) = %q, %v", got, err)
	}
}
