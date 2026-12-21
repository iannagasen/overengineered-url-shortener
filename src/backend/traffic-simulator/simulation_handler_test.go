package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iannagasen/overengineered-url-shortener/src/backend/traffic-simulator/internal/simulation"
	"github.com/prometheus/client_golang/prometheus"
)

// send runs one request through the real routes and returns the recorded response.
func send(t *testing.T, store *simulation.Store, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	newMux(store, prometheus.NewRegistry()).ServeHTTP(rec, req)
	return rec
}

func decodeConfig(t *testing.T, rec *httptest.ResponseRecorder) simulation.Config {
	t.Helper()
	var config simulation.Config
	if err := json.NewDecoder(rec.Body).Decode(&config); err != nil {
		t.Fatalf("response is not a config: %v", err)
	}
	return config
}

func TestGetSimulation_ReturnsCurrentConfig(t *testing.T) {
	store := simulation.NewStore(simulation.DefaultConfig())

	rec := send(t, store, "GET", "/api/simulation", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := decodeConfig(t, rec), simulation.DefaultConfig(); got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestPutSimulation_ReplacesConfigWhenValid(t *testing.T) {
	store := simulation.NewStore(simulation.DefaultConfig())
	body := `{"enabled": true, "requests_per_second": 3,
		"mix": {"create": 1, "redirect": 2, "not_found": 0, "invalid": 0}}`
	want := simulation.Config{Enabled: true, RequestsPerSecond: 3, Mix: simulation.Mix{Create: 1, Redirect: 2}}

	rec := send(t, store, "PUT", "/api/simulation", body)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body)
	}
	if got := decodeConfig(t, rec); got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
	if got := store.Get(); got != want {
		t.Errorf("store = %+v, want %+v", got, want)
	}
}

func TestPutSimulation_RejectsBadBodies(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantInErr string
	}{
		{"not json", `hello`, "invalid JSON"},
		{"empty body", ``, "invalid JSON"},
		{"unknown field", `{"rps": 5}`, "unknown field"},
		{"wrong type", `{"requests_per_second": "five"}`, "invalid JSON"},
		{"fails validation", `{"requests_per_second": -1, "mix": {"create": 1}}`, "requests_per_second"},
		{"missing mix", `{"enabled": true, "requests_per_second": 5}`, "mix weights"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := simulation.NewStore(simulation.DefaultConfig())

			rec := send(t, store, "PUT", "/api/simulation", tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
			if !strings.Contains(rec.Body.String(), tt.wantInErr) {
				t.Errorf("body = %s, want it to contain %q", rec.Body, tt.wantInErr)
			}
			if got, want := store.Get(), simulation.DefaultConfig(); got != want {
				t.Errorf("store changed to %+v, want it unchanged", got)
			}
		})
	}
}

func TestSimulation_OtherMethodsAreNotAllowed(t *testing.T) {
	store := simulation.NewStore(simulation.DefaultConfig())

	rec := send(t, store, "POST", "/api/simulation", "{}")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
