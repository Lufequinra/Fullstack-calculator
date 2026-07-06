package models

import "errors"

// Sentinel errors returned by the calculator service. Handlers translate
// these into appropriate HTTP status codes and JSON error responses.
var (
	// ErrDivisionByZero is returned when a division operation has a zero divisor.
	ErrDivisionByZero = errors.New("division by zero")

	// ErrNegativeSquareRoot is returned when sqrt is requested on a negative number.
	ErrNegativeSquareRoot = errors.New("cannot compute square root of a negative number")

	// ErrUnknownOperation is returned when the requested operation is not supported.
	ErrUnknownOperation = errors.New("unknown operation")

	// ErrInvalidNumber is returned when an operand is NaN, +/-Infinity, or otherwise invalid.
	ErrInvalidNumber = errors.New("invalid number: must be finite")

	// ErrMissingOperand is returned when a required operand is missing from the request.
	ErrMissingOperand = errors.New("missing required operand")

	// ErrResultOverflow is returned when a computed result is not finite (overflow/underflow).
	ErrResultOverflow = errors.New("result is not a finite number")
)
