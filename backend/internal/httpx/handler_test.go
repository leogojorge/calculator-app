package httpx

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	HealthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("expected status 'ok', got %q", body.Status)
	}
}

func TestCalculateHandler(t *testing.T) {
	tests := []struct {
		name       string
		payload    string
		wantStatus int
		wantCode   string
		wantResult string
	}{
		{
			name:       "valid division",
			payload:    `{"operation":"div","a":"10","b":"4"}`,
			wantStatus: http.StatusOK,
			wantResult: "2.5",
		},
		{
			name:       "exact decimal addition without binary float drift",
			payload:    `{"operation":"add","a":"0.1","b":"0.2"}`,
			wantStatus: http.StatusOK,
			wantResult: "0.3",
		},
		{
			name:       "valid unary sqrt",
			payload:    `{"operation":"sqrt","a":"81"}`,
			wantStatus: http.StatusOK,
			wantResult: "9",
		},
		{
			name:       "sqrt with operand b returns 400 INVALID_INPUT",
			payload:    `{"operation":"sqrt","a":"81","b":"2"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_INPUT",
		},
		{
			name:       "negative base with fractional exponent returns 422 INVALID_POWER",
			payload:    `{"operation":"pow","a":"-4","b":"0.5"}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "INVALID_POWER",
		},
		{
			name:       "trailing tokens in json body returns 400 INVALID_JSON",
			payload:    `{"operation":"add","a":"1","b":"2"}{"extra":true}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_JSON",
		},
		{
			name:       "payload exceeding 1 MB is rejected",
			payload:    `{"operation":"add","a":"` + strings.Repeat("1", 1<<20) + `","b":"2"}`,
			wantStatus: http.StatusRequestEntityTooLarge,
			wantCode:   "PAYLOAD_TOO_LARGE",
		},
		{
			name:       "division by zero returns 422",
			payload:    `{"operation":"div","a":"10","b":"0"}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "DIVISION_BY_ZERO",
		},
		{
			name:       "missing operand b on binary op returns 400",
			payload:    `{"operation":"add","a":"5"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "MISSING_OPERAND",
		},
		{
			name:       "invalid operation returns 400",
			payload:    `{"operation":"mod","a":"5","b":"2"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_OPERATION",
		},
		{
			name:       "malformed json returns 400",
			payload:    `{"operation":"add",`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_JSON",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", bytes.NewBufferString(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			CalculateHandler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d; body=%s", tc.wantStatus, rec.Code, rec.Body.String())
			}

			if tc.wantResult != "" {
				var resp CalculateResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to unmarshal success response: %v", err)
				}
				if resp.Result != tc.wantResult {
					t.Fatalf("expected result %q, got %q", tc.wantResult, resp.Result)
				}
			}

			if tc.wantCode != "" {
				var errResp ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
					t.Fatalf("failed to unmarshal error response: %v", err)
				}
				if errResp.Error.Code != tc.wantCode {
					t.Fatalf("expected error code %q, got %q", tc.wantCode, errResp.Error.Code)
				}
			}
		})
	}
}
