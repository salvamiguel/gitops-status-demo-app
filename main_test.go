package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %s", ct)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status ok, got %s", body["status"])
	}
	if body["version"] != Version {
		t.Errorf("expected version %s, got %s", Version, body["version"])
	}
}

func TestHandleStatus(t *testing.T) {
	t.Setenv("APP_COLOR", "#ff0000")
	t.Setenv("ENV", "test")

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	w := httptest.NewRecorder()

	handleStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["version"] != Version {
		t.Errorf("expected version %s, got %v", Version, body["version"])
	}
	if body["color"] != "#ff0000" {
		t.Errorf("expected color #ff0000, got %v", body["color"])
	}
	if body["env"] != "test" {
		t.Errorf("expected env test, got %v", body["env"])
	}
	if _, ok := body["hostname"]; !ok {
		t.Error("expected hostname in response")
	}
	if _, ok := body["uptime"]; !ok {
		t.Error("expected uptime in response")
	}
}

func TestHandleStatusDefaults(t *testing.T) {
	t.Setenv("APP_COLOR", "")
	t.Setenv("ENV", "")
	os.Unsetenv("APP_COLOR")
	os.Unsetenv("ENV")

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	w := httptest.NewRecorder()

	handleStatus(w, req)

	var body map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["env"] != "local" {
		t.Errorf("expected default env local, got %v", body["env"])
	}
}

func TestHandleIndexNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	w := httptest.NewRecorder()

	handleIndex(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestDefaultColor(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{"v1.0.0", "#22c55e"},
		{"v1.2.3", "#22c55e"},
		{"v2.0.0", "#3b82f6"},
		{"v2.5.1", "#3b82f6"},
		{"v3.0.0", "#a855f7"},
		{"v3.1.0", "#a855f7"},
		{"dev", "#6b7280"},
		{"latest", "#6b7280"},
	}

	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			original := Version
			Version = tt.version
			defer func() { Version = original }()

			if got := defaultColor(); got != tt.want {
				t.Errorf("defaultColor() with version %q = %s, want %s", tt.version, got, tt.want)
			}
		})
	}
}
