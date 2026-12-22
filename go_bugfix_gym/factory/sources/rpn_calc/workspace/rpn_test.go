package rpn

import "testing"

func TestAddition(t *testing.T) {
	if got, err := Eval("2 3 +"); err != nil || got != 5 {
		t.Fatalf("Eval(2 3 +) = %d, %v", got, err)
	}
}

func TestMultiplication(t *testing.T) {
	if got, err := Eval("4 5 *"); err != nil || got != 20 {
		t.Fatalf("Eval(4 5 *) = %d, %v", got, err)
	}
}
