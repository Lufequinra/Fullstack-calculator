package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/fullstack-calculator/backend/internal/service"
)

// newTestRouter builds a router backed by the real service, so these tests
// exercise the full handler -> service -> calculator stack.
func newTestRouter() http.Handler {
	svc := service.New()
	return NewRouter(svc)
}

func doRequest(t *testing.T, router http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCalculateHandler_Success(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, `{"operation":"add","a":10,"b":5}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp struct {
		Result float64 `json:"result"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Result != 15 {
		t.Errorf("result = %v, want 15", resp.Result)
	}
}

func TestCalculateHandler_UnarySqrt(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, `{"operation":"sqrt","a":49}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp struct {
		Result float64 `json:"result"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Result != 7 {
		t.Errorf("result = %v, want 7", resp.Result)
	}
}

func TestCalculateHandler_Errors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "division by zero", body: `{"operation":"divide","a":5,"b":0}`, wantStatus: http.StatusBadRequest},
		{name: "unknown operation", body: `{"operation":"modulo","a":1,"b":1}`, wantStatus: http.StatusBadRequest},
		{name: "missing parameters", body: `{"operation":"add","a":1}`, wantStatus: http.StatusBadRequest},
		{name: "invalid json", body: `{not valid json`, wantStatus: http.StatusBadRequest},
		{name: "empty body", body: ``, wantStatus: http.StatusBadRequest},
		{name: "wrong data type", body: `{"operation":"add","a":"ten","b":5}`, wantStatus: http.StatusBadRequest},
		{name: "negative square root", body: `{"operation":"sqrt","a":-16}`, wantStatus: http.StatusBadRequest},
		{name: "null a", body: `{"operation":"add","a":null,"b":5}`, wantStatus: http.StatusBadRequest},
		{name: "unknown field", body: `{"operation":"add","a":1,"b":2,"c":3}`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter()
			rec := doRequest(t, router, tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var errResp struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}
			if errResp.Error == "" {
				t.Error("expected non-empty error message")
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestCalculateHandler_ContentType(t *testing.T) {
	router := newTestRouter()
	rec := doRequest(t, router, `{"operation":"add","a":1,"b":2}`)

	if ct := rec.Header().Get("Content-Type"); !bytes.Contains([]byte(ct), []byte("application/json")) {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}
