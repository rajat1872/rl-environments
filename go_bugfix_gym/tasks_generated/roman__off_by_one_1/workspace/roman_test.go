package roman

import "testing"

func TestToRomanThree(t *testing.T) {
	if got, err := ToRoman(3); err != nil || got != "III" {
		t.Fatalf("ToRoman(3) = %q, %v", got, err)
	}
}

func TestFromRomanSix(t *testing.T) {
	if got, err := FromRoman("VI"); err != nil || got != 6 {
		t.Fatalf("FromRoman(VI) = %d, %v", got, err)
	}
}
