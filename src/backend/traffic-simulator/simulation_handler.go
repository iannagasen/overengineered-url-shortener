package main

import (
	"encoding/json"
	"net/http"

	"github.com/iannagasen/overengineered-url-shortener/src/backend/traffic-simulator/internal/simulation"
)

// simulationHandler serves /api/simulation, like a Spring @RestController.
type simulationHandler struct {
	store *simulation.Store
}

// get answers with the current config.
func (h *simulationHandler) get(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Get())
}

// put replaces the whole config. Fields missing from the body become zero,
// so a partial body usually fails validation.
func (h *simulationHandler) put(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB is far more than a config needs

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // a typo like "rps" is a 400, not silently ignored

	var config simulation.Config
	if err := decoder.Decode(&config); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if err := h.store.Set(config); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, h.store.Get())
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // status is already sent, nothing left to report to
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
