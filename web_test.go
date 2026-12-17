package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(r.Body.String(), `"porta":13800`) { t.Fatal(r.Body.String()) }
}
func TestPost(t *testing.T) {
	r := httptest.NewRecorder()
	handler().ServeHTTP(r, httptest.NewRequest("POST", "/api/curate", strings.NewReader(`{"items":[{"title":"X","family":"F","period":"1900","source":"s","provenance":100,"condition":100,"context":100}]}`)))
	if r.Code != 200 || !strings.Contains(r.Body.String(), `"score":100`) { t.Fatal(r.Code, r.Body.String()) }
}
