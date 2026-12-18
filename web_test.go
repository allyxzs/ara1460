package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	h := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"porta\":14600") {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"cloud_pct":12,"resolution_m":10,"bands":8}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"grade\"") {
		t.Fatalf("analyze %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Satellite Imagery Notebook") {
		t.Fatalf("page %d", rec.Code)
	}
}
