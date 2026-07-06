// Package service contains application/business logic that sits between
// HTTP handlers and the pure calculator package. It is responsible for
// validating requests and translating them into calculator calls.
package service

import (
	"math"

	"github.com/example/fullstack-calculator/backend/internal/models"
	"github.com/example/fullstack-calculator/backend/internal/service/calculator"
)

// CalculatorService exposes calculation use cases to the handler layer.
type CalculatorService struct{}

// New creates a new CalculatorService.
func New() *CalculatorService {
	return &CalculatorService{}
}

// Calculate validates the given request and, if valid, performs the
// requested arithmetic operation. It returns a sentinel error from the
// models package on any validation or arithmetic failure, so handlers can
// map errors to HTTP status codes without knowing calculation details.
func (s *CalculatorService) Calculate(req models.CalculateRequest) (float64, error) {
	arity, ok := calculator.GetArity(req.Operation)
	if !ok {
		return 0, models.ErrUnknownOperation
	}

	if req.A == nil {
		return 0, models.ErrMissingOperand
	}
	if err := validateNumber(*req.A); err != nil {
		return 0, err
	}

	var b float64
	if arity == calculator.Binary {
		if req.B == nil {
			return 0, models.ErrMissingOperand
		}
		if err := validateNumber(*req.B); err != nil {
			return 0, err
		}
		b = *req.B
	}

	return calculator.Execute(req.Operation, *req.A, b)
}

// validateNumber ensures a float64 is finite (not NaN, not +/-Infinity).
// JSON itself cannot encode NaN/Infinity, but this guards against future
// transport changes and defensive-in-depth validation.
func validateNumber(n float64) error {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return models.ErrInvalidNumber
	}
	return nil
}
