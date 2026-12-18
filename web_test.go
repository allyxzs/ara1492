package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":14920`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndAudit(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Corner shop sign") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"fixtures":[{"name":"Lamp","lumens":12000,"shielding":"unshielded","color_temp_k":4000,"upward_percent":35,"hours_per_night":12,"dimming_percent":0}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"shield"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1492") {
		t.Fatal("page")
	}
}
