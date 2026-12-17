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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1108"`) ||
		!strings.Contains(rec.Body.String(), `"porta":11080`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPlan(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pause_breathe"`) ||
		!strings.Contains(rec.Body.String(), `"readiness"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"minutesAvailable":15,"hunger":8,"stress":4,"setting":"work","distractions":["phone","notifications"]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"adj_high_stress"`) ||
		!strings.Contains(rec.Body.String(), `"chk_notifications"`) {
		t.Fatal(rec.Body.String())
	}
}

func TestPlanErrors400(t *testing.T) {
	for _, body := range []string{
		"{bad",
		`{"minutesAvailable":1,"hunger":5,"stress":3}`,
		`{"minutesAvailable":20,"hunger":99,"stress":3}`,
		`{"minutesAvailable":20,"hunger":5,"stress":3,"distractions":["aliens"]}`,
		`{"minutesAvailable":20,"hunger":5,"stress":3,"unknown":1}`,
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "error") {
			t.Fatalf("body %s -> %d %s", body, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET plan should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1108") {
		t.Fatal("page")
	}
}
