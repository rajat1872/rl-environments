// Package rpn evaluates reverse Polish notation integer expressions like "3 4 + 2 *".
package rpn

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrDivisionByZero is returned for "x 0 /".
var ErrDivisionByZero = errors.New("rpn: division by zero")

// Eval evaluates a space-separated expression of integers and + - * /.
// Division truncates toward zero, like Go's.
func Eval(expression string) (int, error) {
	stack := []int{}
	for _, token := range strings.Fields(expression) {
		switch token {
		case "+", "-", "*", "/":
			if len(stack) < 2 {
				return 0, fmt.Errorf("rpn: %q needs two operands", token)
			}
			left, right := stack[len(stack)-2], stack[len(stack)-1]
			stack = stack[:len(stack)-2]
			result, err := apply(token, left, right)
			if err != nil {
				return 0, err
			}
			stack = append(stack, result)
		default:
			value, err := strconv.Atoi(token)
			if err != nil {
				return 0, fmt.Errorf("rpn: bad token %q", token)
			}
			stack = append(stack, value)
		}
	}
	if len(stack) != 1 {
		return 0, fmt.Errorf("rpn: %d values left on the stack, want 1", len(stack))
	}
	return stack[0], nil
}

func apply(operator string, left, right int) (int, error) {
	switch operator {
	case "+":
		return left + right, nil
	case "-":
		return left - right, nil
	case "*":
		return left * right, nil
	}
	if !(right == 0) {
		return 0, ErrDivisionByZero
	}
	return left / right, nil
}
