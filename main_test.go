package errors

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewExampleMux(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		statusCode int
		wantBody   map[string]string
	}{
		{
			name:       "successful response",
			path:       "/ok",
			statusCode: http.StatusOK,
			wantBody: map[string]string{
				"message": "request completed",
			},
		},
		{
			name:       "bad request error",
			path:       "/bad-request",
			statusCode: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "name is required",
			},
		},
		{
			name:       "not found error",
			path:       "/not-found",
			statusCode: http.StatusNotFound,
			wantBody: map[string]string{
				"error": "resource not found",
			},
		},
		{
			name:       "internal server error",
			path:       "/internal-error",
			statusCode: http.StatusInternalServerError,
			wantBody: map[string]string{
				"error": "the server encountered an error",
			},
		},
	}

	handler := NewExampleMux()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.statusCode {
				t.Fatalf("got status %d, want %d", rr.Code, tt.statusCode)
			}

			if got := rr.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("got Content-Type %q, want %q", got, "application/json")
			}

			var gotBody map[string]string
			if err := json.NewDecoder(rr.Body).Decode(&gotBody); err != nil {
				t.Fatalf("decode response body: %v", err)
			}

			for key, wantValue := range tt.wantBody {
				if gotBody[key] != wantValue {
					t.Fatalf("got body[%q] %q, want %q", key, gotBody[key], wantValue)
				}
			}
		})
	}
}
