package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
}

func TestGreetEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantField  string
		wantValue  string
	}{
		{
			name:       "default greeting",
			method:     http.MethodGet,
			target:     "/greet",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "hello, stranger",
		},
		{
			name:       "custom name",
			method:     http.MethodGet,
			target:     "/greet?name=Ubuntu",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "hello, Ubuntu",
		},
		{
			name:       "name too long",
			method:     http.MethodGet,
			target:     "/greet?name=" + strings.Repeat("a", 65),
			wantStatus: http.StatusBadRequest,
			wantField:  "error",
			wantValue:  "name must be 64 characters or fewer",
		},
		{
			name:       "method not allowed",
			method:     http.MethodPost,
			target:     "/greet",
			wantStatus: http.StatusMethodNotAllowed,
			wantField:  "error",
			wantValue:  "method not allowed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()

			greetHandler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}

			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode JSON: %v", err)
			}
			if body[tc.wantField] != tc.wantValue {
				t.Fatalf("expected %s=%q, got %q", tc.wantField, tc.wantValue, body[tc.wantField])
			}
		})
	}
}
