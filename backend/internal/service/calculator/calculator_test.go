package calculator

import (
	"errors"
	"math"
	"testing"

	"github.com/example/fullstack-calculator/backend/internal/models"
)

func TestExecute(t *testing.T) {
	tests := []struct {
		name    string
		op      models.Operation
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "add positive numbers", op: models.OpAdd, a: 2, b: 3, want: 5},
		{name: "add negative numbers", op: models.OpAdd, a: -2, b: -3, want: -5},
		{name: "add decimals", op: models.OpAdd, a: 1.5, b: 2.25, want: 3.75},

		{name: "subtract positive numbers", op: models.OpSubtract, a: 10, b: 4, want: 6},
		{name: "subtract resulting negative", op: models.OpSubtract, a: 4, b: 10, want: -6},

		{name: "multiply positive numbers", op: models.OpMultiply, a: 6, b: 7, want: 42},
		{name: "multiply by zero", op: models.OpMultiply, a: 100, b: 0, want: 0},
		{name: "multiply negatives", op: models.OpMultiply, a: -3, b: -4, want: 12},

		{name: "divide evenly", op: models.OpDivide, a: 10, b: 2, want: 5},
		{name: "divide with remainder", op: models.OpDivide, a: 7, b: 2, want: 3.5},
		{name: "divide by zero", op: models.OpDivide, a: 5, b: 0, wantErr: models.ErrDivisionByZero},
		{name: "divide negative by zero", op: models.OpDivide, a: -5, b: 0, wantErr: models.ErrDivisionByZero},

		{name: "large numbers addition", op: models.OpAdd, a: 1e300, b: 1e300, want: 2e300},

		{name: "power positive exponent", op: models.OpPower, a: 2, b: 10, want: 1024},
		{name: "power zero exponent", op: models.OpPower, a: 5, b: 0, want: 1},
		{name: "power negative exponent", op: models.OpPower, a: 2, b: -1, want: 0.5},

		{name: "sqrt perfect square", op: models.OpSqrt, a: 49, want: 7},
		{name: "sqrt zero", op: models.OpSqrt, a: 0, want: 0},
		{name: "sqrt negative number", op: models.OpSqrt, a: -4, wantErr: models.ErrNegativeSquareRoot},

		{name: "percentage basic", op: models.OpPercent, a: 50, b: 200, want: 25},
		{name: "percentage by zero", op: models.OpPercent, a: 10, b: 0, wantErr: models.ErrDivisionByZero},

		{name: "unknown operation", op: models.Operation("modulo"), a: 1, b: 1, wantErr: models.ErrUnknownOperation},
		{name: "overflow to infinity", op: models.OpPower, a: 10, b: 1000, wantErr: models.ErrResultOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Execute(tt.op, tt.a, tt.b)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Execute(%s, %v, %v) error = %v, want %v", tt.op, tt.a, tt.b, err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Execute(%s, %v, %v) unexpected error: %v", tt.op, tt.a, tt.b, err)
			}

			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Execute(%s, %v, %v) = %v, want %v", tt.op, tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestGetArity(t *testing.T) {
	tests := []struct {
		op        models.Operation
		wantArity Arity
		wantOK    bool
	}{
		{op: models.OpAdd, wantArity: Binary, wantOK: true},
		{op: models.OpDivide, wantArity: Binary, wantOK: true},
		{op: models.OpSqrt, wantArity: Unary, wantOK: true},
		{op: models.Operation("bogus"), wantOK: false},
	}

	for _, tt := range tests {
		t.Run(string(tt.op), func(t *testing.T) {
			arity, ok := GetArity(tt.op)
			if ok != tt.wantOK {
				t.Fatalf("GetArity(%s) ok = %v, want %v", tt.op, ok, tt.wantOK)
			}
			if ok && arity != tt.wantArity {
				t.Errorf("GetArity(%s) = %v, want %v", tt.op, arity, tt.wantArity)
			}
		})
	}
}
