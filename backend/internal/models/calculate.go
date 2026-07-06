package models

// Operation identifies which arithmetic operation to perform.
type Operation string

// Supported operations. Adding a new operation requires:
//  1. A new constant here.
//  2. A new entry in the calculator.Registry (internal/service/calculator).
// No handler or transport code needs to change.
const (
	OpAdd      Operation = "add"
	OpSubtract Operation = "subtract"
	OpMultiply Operation = "multiply"
	OpDivide   Operation = "divide"
	OpPower    Operation = "power"
	OpSqrt     Operation = "sqrt"
	OpPercent  Operation = "percentage"
)

// CalculateRequest is the JSON payload accepted by POST /api/calculate.
//
// "A" is required for every operation. "B" is required only for binary
// operations (add, subtract, multiply, divide, power, percentage) and is
// ignored for unary operations (sqrt). A pointer is used for B so the
// service layer can distinguish "not provided" from "provided as zero".
type CalculateRequest struct {
	Operation Operation `json:"operation"`
	A         *float64  `json:"a"`
	B         *float64  `json:"b,omitempty"`
}

// CalculateResponse is returned on success.
type CalculateResponse struct {
	Result float64 `json:"result"`
}

// ErrorResponse is returned on any failure. Message is always a
// human-readable, user-safe description of what went wrong.
type ErrorResponse struct {
	Error string `json:"error"`
}
