package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	handler := routes()

	tests := []struct {
		method string
		path   string
		status int
		body   string
	}{
		{"GET", "/", 200, "DevSecOps Application\n"},
		{"GET", "/health", 200, "healthy\n"},
		{"GET", "/ready", 200, "ready\n"},
		{"GET", "/version", 200, "dev\n"},
		{"GET", "/unknown", 404, ""},
		{"POST", "/health", 405, ""},
		{"DELETE", "/", 405, ""},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != tc.status {
				t.Errorf("expected status %d, got %d",
					tc.status, recorder.Code)
			}

			if tc.status == http.StatusOK &&
				recorder.Body.String() != tc.body {
				t.Errorf("expected body %q, got %q",
					tc.body, recorder.Body.String())
			}
		})
	}
}
