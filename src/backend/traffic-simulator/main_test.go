package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iannagasen/overengineered-url-shortener/src/backend/traffic-simulator/internal/simulation"
	"github.com/prometheus/client_golang/prometheus"
)

func TestGetHealth(t *testing.T) {
	req := httptest.NewRequest("GET", "/healthz", nil)

	// record what the handler writes
	rec := httptest.NewRecorder()

	getHealth(rec, req)

	wantStatus := http.StatusOK
	if rec.Code != wantStatus {
		t.Errorf("status = %d, want = %d", rec.Code, wantStatus)
	}

	wantBody := "ok"
	if rec.Body.String() != wantBody {
		t.Errorf("body = %q, want %q", rec.Body.String(), wantBody)
	}
}

func TestMetrics_ServesRegisteredMetrics(t *testing.T) {
	registry := prometheus.NewRegistry()
	reg := prometheus.WrapRegistererWith(prometheus.Labels{"application": "traffic-simulator"}, registry)
	store := simulation.NewStore(simulation.DefaultConfig())
	simulation.NewRunner(store, simulation.NewClient("http://unused"), reg)

	rec := httptest.NewRecorder()
	newMux(store, registry).ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))

	want := `simulator_target_requests_per_second{application="traffic-simulator"} 0`
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
		t.Errorf("status = %d, body = %s, want 200 containing %s", rec.Code, rec.Body, want)
	}
}
