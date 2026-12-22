package bignum

import "testing"

func TestAddSmall(t *testing.T) {
	if got, err := Add("12", "30"); err != nil || got != "42" {
		t.Fatalf("Add(12, 30) = %q, %v", got, err)
	}
}

func TestMultiplySmall(t *testing.T) {
	if got, err := Multiply("6", "7"); err != nil || got != "42" {
		t.Fatalf("Multiply(6, 7) = %q, %v", got, err)
	}
}
