package workspace

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetByID_InvalidID(t *testing.T) {
	handler := NewHandler(NewService(fakeStore{}))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/workspaces/abc", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	handler := NewHandler(NewService(fakeStore{}))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/workspaces/1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestCreateSuccess(t *testing.T) {
	handler := NewHandler(NewService(fakeStore{}))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	body := strings.NewReader(`{"name": "Гитара"}`)
	req := httptest.NewRequest("POST", "/workspaces", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusCreated)
	}
	if !strings.Contains(rec.Body.String(), `"name":"Гитара"`) {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}
