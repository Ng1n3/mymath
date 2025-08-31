// Package mymath provides simple math functions.
package mymath

import "golang.org/x/exp/constraints"

// Number is a type constraint that permits any integer or float type.
type Number interface {
	constraints.Integer | constraints.Float
}

// Add returns the sum of two numbers (integers or floats).
//
// For more addition, see  https://www.mathsisfun.com/numbers/addition.html
func Add[T Number](a, b T) T {
	return a + b
}
