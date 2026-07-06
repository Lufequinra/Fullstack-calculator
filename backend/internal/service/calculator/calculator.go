// Package calculator contains pure arithmetic logic, fully isolated from
// HTTP concerns. Each operation is implemented independently and registered
// in a lookup table, so adding a new operation never requires touching
// existing operations or the dispatch logic.
package calculator

import (
	"math"

	"github.com/example/fullstack-calculator/backend/internal/models"
)

// Arity describes how many operands an operation requires.
type Arity int

const (
	// Unary operations use only the first operand (e.g. sqrt).
	Unary Arity = 1
	// Binary operations require both operands (e.g. add, divide).
	Binary Arity = 2
)

// Fn is the signature every arithmetic operation implements.
// For unary operations, b is ignored (pass 0).
type Fn func(a, b float64) (float64, error)

// operation bundles a function with its arity so the service layer knows
// whether to require a second operand before invoking it.
type operation struct {
	arity Arity
	fn    Fn
}

// Registry maps each supported Operation to its implementation.
// To add a new operation: implement a Fn (in this package or its own file)
// and add one line here.
var Registry = map[models.Operation]operation{
	models.OpAdd:      {arity: Binary, fn: Add},
	models.OpSubtract: {arity: Binary, fn: Subtract},
	models.OpMultiply: {arity: Binary, fn: Multiply},
	models.OpDivide:   {arity: Binary, fn: Divide},
	models.OpPower:    {arity: Binary, fn: Power},
	models.OpSqrt:     {arity: Unary, fn: Sqrt},
	models.OpPercent:  {arity: Binary, fn: Percentage},
}

// Arity reports how many operands the given operation requires, and whether
// the operation is known at all.
func GetArity(op models.Operation) (Arity, bool) {
	entry, ok := Registry[op]
	if !ok {
		return 0, false
	}
	return entry.arity, true
}

// Execute runs the requested operation against the given operands.
// Callers are responsible for ensuring b is supplied for binary operations
// (see GetArity); this function does not itself validate arity.
func Execute(op models.Operation, a, b float64) (float64, error) {
	entry, ok := Registry[op]
	if !ok {
		return 0, models.ErrUnknownOperation
	}
	result, err := entry.fn(a, b)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, models.ErrResultOverflow
	}
	return result, nil
}

// Add returns a + b.
func Add(a, b float64) (float64, error) {
	return a + b, nil
}

// Subtract returns a - b.
func Subtract(a, b float64) (float64, error) {
	return a - b, nil
}

// Multiply returns a * b.
func Multiply(a, b float64) (float64, error) {
	return a * b, nil
}

// Divide returns a / b. Returns ErrDivisionByZero if b is zero.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, models.ErrDivisionByZero
	}
	return a / b, nil
}

// Power returns a raised to the power of b.
func Power(a, b float64) (float64, error) {
	return math.Pow(a, b), nil
}

// Sqrt returns the square root of a. b is ignored.
// Returns ErrNegativeSquareRoot if a is negative.
func Sqrt(a, _ float64) (float64, error) {
	if a < 0 {
		return 0, models.ErrNegativeSquareRoot
	}
	return math.Sqrt(a), nil
}

// Percentage returns a as a percentage of b, i.e. (a / b) * 100.
// Returns ErrDivisionByZero if b is zero.
func Percentage(a, b float64) (float64, error) {
	if b == 0 {
		return 0, models.ErrDivisionByZero
	}
	return (a / b) * 100, nil
}
