package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteSuccess_DefaultStatus(t *testing.T) {
	w := httptest.NewRecorder()

	WriteSuccess(w, map[string]string{"key": "value"}, "ok")

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var meta defaultMeta
	if err := json.NewDecoder(w.Body).Decode(&meta); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", ct)
	}
	if meta.Message != "ok" {
		t.Errorf("expected message %q, got %q", "ok", meta.Message)
	}
	if meta.HttpStatus != http.StatusOK {
		t.Errorf("expected http_status %d, got %d", http.StatusOK, meta.HttpStatus)
	}
}

func TestWriteSuccess_CustomStatus(t *testing.T) {
	w := httptest.NewRecorder()

	WriteSuccess(w, nil, "created", http.StatusCreated)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var meta defaultMeta
	if err := json.NewDecoder(w.Body).Decode(&meta); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", ct)
	}
	if meta.Message != "created" {
		t.Errorf("expected message %q, got %q", "created", meta.Message)
	}
	if meta.HttpStatus != http.StatusCreated {
		t.Errorf("expected http_status %d, got %d", http.StatusCreated, meta.HttpStatus)
	}
}

func TestWriteError_DefaultStatus(t *testing.T) {
	w := httptest.NewRecorder()

	WriteError(w, errors.New("something went wrong"))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	var meta defaultMeta
	if err := json.NewDecoder(w.Body).Decode(&meta); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", ct)
	}
	if meta.Message != "something went wrong" {
		t.Errorf("expected message %q, got %q", "something went wrong", meta.Message)
	}
	if meta.HttpStatus != http.StatusInternalServerError {
		t.Errorf("expected http_status %d, got %d", http.StatusInternalServerError, meta.HttpStatus)
	}
}

func TestWriteError_CustomStatus(t *testing.T) {
	w := httptest.NewRecorder()

	WriteError(w, errors.New("not found"), http.StatusNotFound)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	var meta defaultMeta
	if err := json.NewDecoder(w.Body).Decode(&meta); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type %q, got %q", "application/json", ct)
	}
	if meta.Message != "not found" {
		t.Errorf("expected message %q, got %q", "not found", meta.Message)
	}
	if meta.HttpStatus != http.StatusNotFound {
		t.Errorf("expected http_status %d, got %d", http.StatusNotFound, meta.HttpStatus)
	}
}
