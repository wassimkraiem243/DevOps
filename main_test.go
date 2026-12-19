package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestHealth(t *testing.T) {
	rec := do(newMux(newStore()), "GET", "/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
}

func TestCreateAndGetTask(t *testing.T) {
	mux := newMux(newStore())
	if rec := do(mux, "POST", "/tasks", `{"title":"learn devops"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d, want 201", rec.Code)
	}
	if rec := do(mux, "GET", "/tasks/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("get: got %d, want 200", rec.Code)
	}
}

func TestCreateTaskWithoutTitle(t *testing.T) {
	rec := do(newMux(newStore()), "POST", "/tasks", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestGetMissingTask(t *testing.T) {
	rec := do(newMux(newStore()), "GET", "/tasks/999", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
}

func TestDeleteTask(t *testing.T) {
	mux := newMux(newStore())
	do(mux, "POST", "/tasks", `{"title":"temp"}`)
	if rec := do(mux, "DELETE", "/tasks/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", rec.Code)
	}
	if rec := do(mux, "GET", "/tasks/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("after delete: got %d, want 404", rec.Code)
	}
}
