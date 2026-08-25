package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	srv := New(":0")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestWorkEndpoint(t *testing.T) {
	srv := New(":0")
	body := `{"workIndex":12.0,"feedUm":5000,"productUm":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/work", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"work"`) {
		t.Fatalf("missing work: %s", w.Body.String())
	}
}

func TestWorkEndpointInvalid(t *testing.T) {
	srv := New(":0")
	body := `{"workIndex":12.0,"feedUm":100,"productUm":5000}`
	req := httptest.NewRequest(http.MethodPost, "/api/work", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d", w.Code)
	}
}

func TestInvertEndpoint(t *testing.T) {
	srv := New(":0")
	body := `{"work":10.0,"feedUm":5000,"productUm":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/invert", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"workIndex"`) {
		t.Fatalf("missing workIndex: %s", w.Body.String())
	}
}

func TestCompareEndpoint(t *testing.T) {
	srv := New(":0")
	body := `{"workIndex":12.0,"feedUm":5000,"productUm":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/compare", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDensityEndpoint(t *testing.T) {
	srv := New(":0")
	body := `{"workIndex":12.0,"feedUm":5000,"productUm":100,"densityTPerM3":2.7}`
	req := httptest.NewRequest(http.MethodPost, "/api/density", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"kwhPerTonne"`) {
		t.Fatalf("missing kwhPerTonne: %s", w.Body.String())
	}
}

func TestMethodNotAllowed(t *testing.T) {
	srv := New(":0")
	req := httptest.NewRequest(http.MethodGet, "/api/work", nil)
	w := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", w.Code)
	}
}
