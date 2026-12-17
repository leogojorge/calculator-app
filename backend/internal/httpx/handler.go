package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strings"

	"calculator-app/internal/calc"
)

const (
	maxRequestBodyBytes = 1 << 20 // 1 MB
	defaultMaxDecimals  = 18
)

type Operation string

const (
	OpAdd     Operation = "add"
	OpSub     Operation = "sub"
	OpMul     Operation = "mul"
	OpDiv     Operation = "div"
	OpPow     Operation = "pow"
	OpSqrt    Operation = "sqrt"
	OpPercent Operation = "percent"
)

type CalculateRequest struct {
	Operation Operation `json:"operation"`
	A         *string   `json:"a"`
	B         *string   `json:"b,omitempty"`
}

type CalculateResponse struct {
	Operation Operation `json:"operation"`
	A         string    `json:"a"`
	B         *string   `json:"b,omitempty"`
	Result    string    `json:"result"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

func isBinary(op Operation) bool {
	switch op {
	case OpAdd, OpSub, OpMul, OpDiv, OpPow, OpPercent:
		return true
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message, field string) {
	writeJSON(w, status, ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Field:   field,
		},
	})
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed.", "")
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

func CalculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed.", "")
		return
	}

	// Limit request body size to 1MB
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	defer r.Body.Close()

	var req CalculateRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body must not exceed 1 MB.", "")
			return
		}
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Request body must be valid JSON.", "")
		return
	}

	// ensure there are no trailing tokens/JSON objects in the stream
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Request body must contain only a single JSON object.", "")
		return
	}

	binary := isBinary(req.Operation)
	if !binary && req.Operation != OpSqrt {
		writeError(w, http.StatusBadRequest, "INVALID_OPERATION", "Unsupported operation.", "operation")
		return
	}

	if !binary && req.B != nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Operand 'b' is not allowed for operation 'sqrt'.", "b")
		return
	}

	if req.A == nil {
		writeError(w, http.StatusBadRequest, "MISSING_OPERAND", "Operand 'a' is required.", "a")
		return
	}

	aRat, err := calc.ParseRat(*req.A)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_NUMBER", "Operand 'a' must be a valid decimal or rational number.", "a")
		return
	}

	var (
		bRat  *big.Rat
		respB *string
	)
	if binary {
		if req.B == nil {
			writeError(w, http.StatusBadRequest, "MISSING_OPERAND", "Operand 'b' is required for this operation.", "b")
			return
		}
		bRat, err = calc.ParseRat(*req.B)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_NUMBER", "Operand 'b' must be a valid decimal or rational number.", "b")
			return
		}
		bCopy := strings.TrimSpace(*req.B)
		respB = &bCopy
	}

	var res *big.Rat

	switch req.Operation {
	case OpAdd:
		res, err = calc.Add(aRat, bRat)
	case OpSub:
		res, err = calc.Sub(aRat, bRat)
	case OpMul:
		res, err = calc.Mul(aRat, bRat)
	case OpDiv:
		res, err = calc.Div(aRat, bRat)
	case OpPow:
		res, err = calc.Pow(aRat, bRat)
	case OpPercent:
		res, err = calc.Percent(aRat, bRat)
	case OpSqrt:
		res, err = calc.Sqrt(aRat)
	}

	if err != nil {
		switch {
		case errors.Is(err, calc.ErrInvalidPower):
			writeError(w, http.StatusUnprocessableEntity, "INVALID_POWER", err.Error(), "b")
		case errors.Is(err, calc.ErrDivisionByZero):
			writeError(w, http.StatusUnprocessableEntity, "DIVISION_BY_ZERO", "Cannot divide by zero.", "b")
		case errors.Is(err, calc.ErrNegativeSqrt):
			writeError(w, http.StatusUnprocessableEntity, "NEGATIVE_SQRT", "Cannot calculate square root of a negative number.", "a")
		case errors.Is(err, calc.ErrOverflowResult):
			writeError(w, http.StatusUnprocessableEntity, "OVERFLOW_RESULT", "Calculation result exceeded supported range.", "")
		default:
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), "")
		}
		return
	}

	writeJSON(w, http.StatusOK, CalculateResponse{
		Operation: req.Operation,
		A:         strings.TrimSpace(*req.A),
		B:         respB,
		Result:    calc.FormatRat(res, defaultMaxDecimals),
	})
}
