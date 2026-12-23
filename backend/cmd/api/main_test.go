package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthWithoutDatabase(t *testing.T) {
	w := httptest.NewRecorder()
	routes(nil).ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestRateLimit(t *testing.T) {
	t.Setenv("TRUST_EDGE", "false")
	h := protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for i := 0; i < 21; i++ {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", nil)
		req.Header.Set("X-FoodRadar-IP", fmt.Sprintf("192.0.2.%d", i))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if (i < 20 && w.Code != 204) || (i == 20 && w.Code != 429) {
			t.Fatal(i, w.Code)
		}
	}
}
func TestMissingRequestHeader(t *testing.T) {
	w := httptest.NewRecorder()
	routes(nil).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/auth/register", nil))
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
