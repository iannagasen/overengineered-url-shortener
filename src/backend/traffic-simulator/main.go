package main

import (
	"log"
	"net/http"
	"os"

	"github.com/iannagasen/overengineered-url-shortener/src/backend/traffic-simulator/internal/simulation"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	store := simulation.NewStore(simulation.DefaultConfig())

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux(store)))
}

// newMux maps every route to its handler. Tests use it too, so they go
// through the same routing as the real server.
func newMux(store *simulation.Store) *http.ServeMux {
	sim := &simulationHandler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", getHealth)
	mux.HandleFunc("GET /api/simulation", sim.get)
	mux.HandleFunc("PUT /api/simulation", sim.put)
	return mux
}

func getHealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
