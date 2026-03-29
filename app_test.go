package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

type testErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type testMessageResponse struct {
	Message string `json:"message"`
}

func newTestApp() *fiber.App {
	store.ResetTasks()
	return NewApp()
}

func performRequest(t *testing.T, app *fiber.App, method, path string, body []byte, contentType string) (*http.Response, []byte) {
	t.Helper()

	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	return resp, respBody
}

func decodeJSON[T any](t *testing.T, body []byte) T {
	t.Helper()

	var payload T
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	return payload
}

func TestGetTaskReturnsBadRequestForInvalidID(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(t, app, http.MethodGet, "/tasks/abc", nil, "")

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	payload := decodeJSON[testErrorResponse](t, body)
	if payload.Error.Code != "invalid_task_id" {
		t.Fatalf("expected error code %q, got %q", "invalid_task_id", payload.Error.Code)
	}
}

func TestGetTaskReturnsNotFoundForMissingTask(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(t, app, http.MethodGet, "/tasks/999", nil, "")

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}

	payload := decodeJSON[testErrorResponse](t, body)
	if payload.Error.Code != "task_not_found" {
		t.Fatalf("expected error code %q, got %q", "task_not_found", payload.Error.Code)
	}
}

func TestCreateTaskReturnsCreated(t *testing.T) {
	app := newTestApp()

	resp, _ := performRequest(
		t,
		app,
		http.MethodPost,
		"/tasks",
		[]byte(`{"id":3,"title":"Write tests","done":true}`),
		"application/json",
	)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}
}

func TestCreateTaskRejectsMalformedJSON(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(
		t,
		app,
		http.MethodPost,
		"/tasks",
		[]byte(`{"id":`),
		"application/json",
	)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	payload := decodeJSON[testErrorResponse](t, body)
	if payload.Error.Code != "invalid_request_body" {
		t.Fatalf("expected error code %q, got %q", "invalid_request_body", payload.Error.Code)
	}
}

func TestCreateTaskRejectsUnknownFields(t *testing.T) {
	app := newTestApp()

	resp, _ := performRequest(
		t,
		app,
		http.MethodPost,
		"/tasks",
		[]byte(`{"id":3,"title":"Write tests","done":false,"extra":"x"}`),
		"application/json",
	)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestCreateTaskRejectsMissingTitle(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(
		t,
		app,
		http.MethodPost,
		"/tasks",
		[]byte(`{"id":3,"done":false}`),
		"application/json",
	)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	payload := decodeJSON[testErrorResponse](t, body)
	if payload.Error.Code != "missing_task_title" {
		t.Fatalf("expected error code %q, got %q", "missing_task_title", payload.Error.Code)
	}
}

func TestCreateTaskRejectsDuplicateID(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(
		t,
		app,
		http.MethodPost,
		"/tasks",
		[]byte(`{"id":1,"title":"Duplicate","done":false}`),
		"application/json",
	)

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
	}

	payload := decodeJSON[testErrorResponse](t, body)
	if payload.Error.Code != "task_already_exists" {
		t.Fatalf("expected error code %q, got %q", "task_already_exists", payload.Error.Code)
	}
}

func TestDeleteTaskReturnsNotFoundWhenMissing(t *testing.T) {
	app := newTestApp()

	resp, _ := performRequest(t, app, http.MethodDelete, "/tasks/999", nil, "")

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestDeleteTaskReturnsSuccessWhenDeleted(t *testing.T) {
	app := newTestApp()

	resp, body := performRequest(t, app, http.MethodDelete, "/tasks/1", nil, "")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	payload := decodeJSON[testMessageResponse](t, body)
	if payload.Message != "task deleted" {
		t.Fatalf("expected message %q, got %q", "task deleted", payload.Message)
	}
}
