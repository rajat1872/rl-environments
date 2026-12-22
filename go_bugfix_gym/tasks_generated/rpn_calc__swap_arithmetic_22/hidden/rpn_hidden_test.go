package rpn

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

func expectValue(t *testing.T, expression string, want int) {
	t.Helper()
	if got, err := Eval(expression); err != nil || got != want {
		t.Fatalf("Eval(%q) = %d, %v; want %d", expression, got, err, want)
	}
}

func expectError(t *testing.T, expression string) {
	t.Helper()
	if got, err := Eval(expression); err == nil {
		t.Fatalf("Eval(%q) = %d, want an error", expression, got)
	}
}

func TestHiddenSingleNumber(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "42", 42)
}

func TestHiddenSubtractionOrder(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "10 4 -", 6)
}

func TestHiddenDivisionOrder(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "20 5 /", 4)
}

func TestHiddenDivisionTruncates(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "7 2 /", 3)
}

func TestHiddenNegativeOperands(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "-3 4 *", -12)
}

func TestHiddenNestedExpression(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "3 4 + 2 *", 14)
}

func TestHiddenLongerExpression(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "5 1 2 + 4 * + 3 -", 14)
}

func TestHiddenExtraWhitespace(t *testing.T) {
	defer failOnPanic(t)
	expectValue(t, "  1   2\t+ ", 3)
}

func TestHiddenDivisionByZero(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Eval("1 0 /"); !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("Eval(1 0 /) err = %v, want ErrDivisionByZero", err)
	}
}

func TestHiddenTooFewOperands(t *testing.T) {
	defer failOnPanic(t)
	expectError(t, "1 +")
}

func TestHiddenLeftoverValues(t *testing.T) {
	defer failOnPanic(t)
	expectError(t, "1 2 3 +")
}

func TestHiddenEmptyExpression(t *testing.T) {
	defer failOnPanic(t)
	expectError(t, "")
}

func TestHiddenBadToken(t *testing.T) {
	defer failOnPanic(t)
	expectError(t, "1 two +")
}
