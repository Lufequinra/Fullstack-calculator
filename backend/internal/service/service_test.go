package service

import (
	"errors"
	"testing"

	"github.com/example/fullstack-calculator/backend/internal/models"
)

func f(v float64) *float64 { return &v }

func TestCalculatorService_Calculate(t *testing.T) {
	svc := New()

	tests := []struct {
		name    string
		req     models.CalculateRequest
		want    float64
		wantErr error
	}{
		{
			name: "valid addition",
			req:  models.CalculateRequest{Operation: models.OpAdd, A: f(2), B: f(3)},
			want: 5,
		},
		{
			name: "valid unary sqrt ignores b",
			req:  models.CalculateRequest{Operation: models.OpSqrt, A: f(49)},
			want: 7,
		},
		{
			name:    "missing operand a",
			req:     models.CalculateRequest{Operation: models.OpAdd, B: f(3)},
			wantErr: models.ErrMissingOperand,
		},
		{
			name:    "missing operand b for binary op",
			req:     models.CalculateRequest{Operation: models.OpAdd, A: f(2)},
			wantErr: models.ErrMissingOperand,
		},
		{
			name:    "unknown operation",
			req:     models.CalculateRequest{Operation: models.Operation("cube"), A: f(2), B: f(3)},
			wantErr: models.ErrUnknownOperation,
		},
		{
			name:    "division by zero",
			req:     models.CalculateRequest{Operation: models.OpDivide, A: f(10), B: f(0)},
			wantErr: models.ErrDivisionByZero,
		},
		{
			name:    "negative square root",
			req:     models.CalculateRequest{Operation: models.OpSqrt, A: f(-9)},
			wantErr: models.ErrNegativeSquareRoot,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Calculate(tt.req)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Calculate() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Calculate() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}
