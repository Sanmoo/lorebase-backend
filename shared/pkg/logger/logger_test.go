package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	buf.ReadFrom(r)
	return buf.String()
}

func TestLogger_Info(t *testing.T) {
	output := captureOutput(func() {
		log := New("test-service")
		log.Info("Test message", map[string]interface{}{"key": "value", "number": 42})
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if entry["level"] != "INFO" {
		t.Errorf("Expected level INFO, got %v", entry["level"])
	}
	if entry["service"] != "test-service" {
		t.Errorf("Expected service test-service, got %v", entry["service"])
	}
	if entry["message"] != "Test message" {
		t.Errorf("Expected message 'Test message', got %v", entry["message"])
	}
	if entry["key"] != "value" {
		t.Errorf("Expected key 'value', got %v", entry["key"])
	}
	if entry["number"] != float64(42) {
		t.Errorf("Expected number 42, got %v", entry["number"])
	}
	if entry["timestamp"] == "" {
		t.Error("Expected timestamp to be present")
	}
}

func TestLogger_Error(t *testing.T) {
	testErr := errors.New("test error")
	output := captureOutput(func() {
		log := New("test-service")
		log.Error("Error occurred", testErr, map[string]interface{}{"user_id": "123"})
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if entry["level"] != "ERROR" {
		t.Errorf("Expected level ERROR, got %v", entry["level"])
	}
	if entry["error"] != "test error" {
		t.Errorf("Expected error 'test error', got %v", entry["error"])
	}
	if entry["user_id"] != "123" {
		t.Errorf("Expected user_id '123', got %v", entry["user_id"])
	}
}

func TestLogger_ErrorNilFields(t *testing.T) {
	testErr := errors.New("another error")
	output := captureOutput(func() {
		log := New("test-service")
		log.Error("Error occurred", testErr, nil)
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if entry["level"] != "ERROR" {
		t.Errorf("Expected level ERROR, got %v", entry["level"])
	}
	if entry["error"] != "another error" {
		t.Errorf("Expected error 'another error', got %v", entry["error"])
	}
}

func TestLogger_ErrorNilError(t *testing.T) {
	output := captureOutput(func() {
		log := New("test-service")
		log.Error("Error occurred", nil, map[string]interface{}{"key": "value"})
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if entry["level"] != "ERROR" {
		t.Errorf("Expected level ERROR, got %v", entry["level"])
	}
	// When err is nil, error field should not be present
	if _, exists := entry["error"]; exists {
		t.Error("Expected error field to not be present when err is nil")
	}
}
