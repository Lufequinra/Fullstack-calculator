// Package handlers contains HTTP transport logic only: decoding requests,
// invoking the service layer, and encoding responses. No business logic
// or arithmetic lives here.
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/example/fullstack-calculator/backend/internal/models"
)

// calculatorService is the subset of service.CalculatorService that
// handlers depend on. Defining it as an interface keeps handlers testable
// without a real service implementation.
type calculatorService interface {
	Calculate(req models.CalculateRequest) (float64, error)
}

// CalculatorHandler handles HTTP requests for calculator operations.
type CalculatorHandler struct {
	service calculatorService
}

// NewCalculatorHandler creates a handler backed by the given service.
func NewCalculatorHandler(service calculatorService) *CalculatorHandler {
	return &CalculatorHandler{service: service}
}

// Calculate handles POST /api/calculate.
func (h *CalculatorHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	var req models.CalculateRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid or malformed JSON body")
		return
	}

	result, err := h.service.Calculate(req)
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, models.CalculateResponse{Result: result})
}

// statusForError maps a service-layer error to an HTTP status code.
// Validation/user errors map to 400; anything unrecognized maps to 500
// out of an abundance of caution, though in practice the service only
// ever returns the sentinel errors below.
func statusForError(err error) int {
	switch {
	case errors.Is(err, models.ErrDivisionByZero),
		errors.Is(err, models.ErrNegativeSquareRoot),
		errors.Is(err, models.ErrUnknownOperation),
		errors.Is(err, models.ErrInvalidNumber),
		errors.Is(err, models.ErrMissingOperand),
		errors.Is(err, models.ErrResultOverflow):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: message})
}
