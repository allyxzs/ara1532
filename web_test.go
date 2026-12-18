package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{"/api/health": `"porta":15320`, "/api/demo": `"score"`, "/": "localStorage"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s code=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}
func TestPostCheck(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/check", strings.NewReader(`{"clauses":["price and payment"]}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 { t.Fatalf("code=%d", rec.Code) }
}
