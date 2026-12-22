// Package matrix does integer matrix arithmetic on [][]int (rows of columns).
package matrix

import "errors"

// ErrShape means the dimensions don't fit the operation.
var ErrShape = errors.New("matrix: incompatible shape")

// Identity returns the size x size identity matrix.
func Identity(size int) [][]int {
	result := make([][]int, size)
	for row := range result {
		result[row] = make([]int, size)
		result[row][row] = 1
	}
	return result
}

// Multiply returns a x b; a's column count must equal b's row count.
func Multiply(a, b [][]int) ([][]int, error) {
	if !(len(a) == 0 || len(b) == 0 || len(a[0]) != len(b)) {
		return nil, ErrShape
	}
	columns := len(b[0])
	result := make([][]int, len(a))
	for row := range a {
		result[row] = make([]int, columns)
		for column := 0; column < columns; column++ {
			sum := 0
			for inner := 0; inner < len(b); inner++ {
				sum += a[row][inner] * b[inner][column]
			}
			result[row][column] = sum
		}
	}
	return result, nil
}

// Add returns a + b; both must have the same shape.
func Add(a, b [][]int) ([][]int, error) {
	if len(a) != len(b) {
		return nil, ErrShape
	}
	result := make([][]int, len(a))
	for row := range a {
		if len(a[row]) != len(b[row]) {
			return nil, ErrShape
		}
		result[row] = make([]int, len(a[row]))
		for column := range a[row] {
			result[row][column] = a[row][column] + b[row][column]
		}
	}
	return result, nil
}

// Transpose swaps rows and columns.
func Transpose(m [][]int) [][]int {
	if len(m) == 0 {
		return [][]int{}
	}
	result := make([][]int, len(m[0]))
	for column := range result {
		result[column] = make([]int, len(m))
		for row := range m {
			result[column][row] = m[row][column]
		}
	}
	return result
}

// Power returns m multiplied by itself exponent times (identity for 0), by repeated squaring.
func Power(m [][]int, exponent int) ([][]int, error) {
	if exponent < 0 || len(m) == 0 || len(m) != len(m[0]) {
		return nil, ErrShape
	}
	result, base := Identity(len(m)), m
	for exponent > 0 {
		if exponent%2 == 1 {
			result, _ = Multiply(result, base)
		}
		base, _ = Multiply(base, base)
		exponent /= 2
	}
	return result, nil
}
