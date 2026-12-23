package main

import (
	"encoding/json"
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
		{"POST", "/info", 405, ""},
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
func TestInfo(t *testing.T) {
	originalVersion := version

	t.Cleanup(func() {
		version = originalVersion
	})

	version = "test-release-123"

	handler := routes()

	req := httptest.NewRequest(http.MethodGet, "/info", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected Content-Type: %s",
			recorder.Header().Get("Content-Type"))
	}

	var info map[string]string

	if err := json.Unmarshal(recorder.Body.Bytes(), &info); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if info["application"] != "devsecops-app" {
		t.Errorf("unexpected application name: %s",
			info["application"])
	}

	if info["version"] != "test-release-123" {
		t.Errorf("unexpected version: %s", info["version"])
	}

	if len(info) != 2 {
		t.Errorf("unexpected number of response fields: %d",
			len(info))
	}
}
