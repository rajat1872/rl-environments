package matrix

import (
	"reflect"
	"testing"
)

func TestMultiplySquare(t *testing.T) {
	got, err := Multiply([][]int{{1, 2}, {3, 4}}, [][]int{{5, 6}, {7, 8}})
	if err != nil || !reflect.DeepEqual(got, [][]int{{19, 22}, {43, 50}}) {
		t.Fatalf("Multiply = %v, %v", got, err)
	}
}

func TestAddSquare(t *testing.T) {
	got, err := Add([][]int{{1, 2}, {3, 4}}, [][]int{{1, 1}, {1, 1}})
	if err != nil || !reflect.DeepEqual(got, [][]int{{2, 3}, {4, 5}}) {
		t.Fatalf("Add = %v, %v", got, err)
	}
}
