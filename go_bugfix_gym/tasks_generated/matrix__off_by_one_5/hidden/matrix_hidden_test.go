package matrix

import (
	"errors"
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenIdentityDiagonal(t *testing.T) {
	defer failOnPanic(t)
	if got := Identity(3); !reflect.DeepEqual(got, [][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}) {
		t.Fatalf("Identity(3) = %v", got)
	}
}

func TestHiddenMultiplyRectangular(t *testing.T) {
	defer failOnPanic(t)
	got, err := Multiply([][]int{{1, 2, 3}, {4, 5, 6}}, [][]int{{7, 8}, {9, 10}, {11, 12}})
	if err != nil || !reflect.DeepEqual(got, [][]int{{58, 64}, {139, 154}}) {
		t.Fatalf("2x3 * 3x2 = %v, %v", got, err)
	}
}

func TestHiddenMultiplyRowByColumn(t *testing.T) {
	defer failOnPanic(t)
	got, err := Multiply([][]int{{1, 2, 3}}, [][]int{{4}, {5}, {6}})
	if err != nil || !reflect.DeepEqual(got, [][]int{{32}}) {
		t.Fatalf("1x3 * 3x1 = %v, %v", got, err)
	}
}

func TestHiddenMultiplyShapeMismatch(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Multiply([][]int{{1, 2}}, [][]int{{1, 2}}); !errors.Is(err, ErrShape) {
		t.Fatalf("1x2 * 1x2 err = %v, want ErrShape", err)
	}
}

func TestHiddenMultiplyEmptyErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Multiply(nil, [][]int{{1}}); !errors.Is(err, ErrShape) {
		t.Fatalf("empty * 1x1 err = %v, want ErrShape", err)
	}
}

func TestHiddenMultiplyByIdentity(t *testing.T) {
	defer failOnPanic(t)
	m := [][]int{{2, -1}, {0, 3}}
	got, _ := Multiply(m, Identity(2))
	if !reflect.DeepEqual(got, m) {
		t.Fatalf("m * I = %v", got)
	}
}

func TestHiddenMultiplyNegatives(t *testing.T) {
	defer failOnPanic(t)
	got, _ := Multiply([][]int{{-1, 2}}, [][]int{{3}, {-4}})
	if !reflect.DeepEqual(got, [][]int{{-11}}) {
		t.Fatalf("got %v, want [[-11]]", got)
	}
}

func TestHiddenAddShapeMismatch(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Add([][]int{{1, 2}}, [][]int{{1}}); !errors.Is(err, ErrShape) {
		t.Fatalf("Add of 1x2 and 1x1 err = %v", err)
	}
}

func TestHiddenAddRowCountMismatch(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Add([][]int{{1}, {2}}, [][]int{{1}}); !errors.Is(err, ErrShape) {
		t.Fatalf("Add of 2x1 and 1x1 err = %v", err)
	}
}

func TestHiddenTransposeRectangular(t *testing.T) {
	defer failOnPanic(t)
	if got := Transpose([][]int{{1, 2, 3}, {4, 5, 6}}); !reflect.DeepEqual(got, [][]int{{1, 4}, {2, 5}, {3, 6}}) {
		t.Fatalf("Transpose = %v", got)
	}
}

func TestHiddenTransposeEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Transpose(nil); got == nil || len(got) != 0 {
		t.Fatalf("Transpose(nil) = %#v, want empty non-nil", got)
	}
}

func TestHiddenPowerZeroIsIdentity(t *testing.T) {
	defer failOnPanic(t)
	got, err := Power([][]int{{5, 6}, {7, 8}}, 0)
	if err != nil || !reflect.DeepEqual(got, Identity(2)) {
		t.Fatalf("m^0 = %v, %v", got, err)
	}
}

func TestHiddenPowerFibonacci(t *testing.T) {
	defer failOnPanic(t)
	got, err := Power([][]int{{1, 1}, {1, 0}}, 10)
	if err != nil || got[0][1] != 55 || got[0][0] != 89 {
		t.Fatalf("fib^10 = %v, %v; want [[89 55] [55 34]]", got, err)
	}
}

func TestHiddenPowerOddExponent(t *testing.T) {
	defer failOnPanic(t)
	got, _ := Power([][]int{{2}}, 5)
	if !reflect.DeepEqual(got, [][]int{{32}}) {
		t.Fatalf("[[2]]^5 = %v, want [[32]]", got)
	}
}

func TestHiddenPowerRejectsBadInput(t *testing.T) {
	defer failOnPanic(t)
	_, nonSquare := Power([][]int{{1, 2}}, 2)
	_, negative := Power([][]int{{1}}, -1)
	if !errors.Is(nonSquare, ErrShape) || !errors.Is(negative, ErrShape) {
		t.Fatalf("non-square err = %v, negative exponent err = %v", nonSquare, negative)
	}
}
