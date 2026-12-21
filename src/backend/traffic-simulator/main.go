package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iannagasen/overengineered-url-shortener/src/backend/traffic-simulator/internal/simulation"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	port := envOr("PORT", "8080")
	// Default: the shortener's port-forward from skaffold dev
	shortenerURL := envOr("SHORTENER_URL", "http://localhost:8081")

	// Cancelled on Ctrl+C, or on SIGTERM when Kubernetes stops the pod
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Own registry instead of the global default: only what we register is served
	registry := prometheus.NewRegistry()
	// Every metric gets application="traffic-simulator", like the shortener's common tag
	reg := prometheus.WrapRegistererWith(prometheus.Labels{"application": "traffic-simulator"}, registry)
	reg.MustRegister(
		collectors.NewGoCollector(),                                       // go_*: goroutines, GC, memory
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), // process_*: CPU, memory, open files
	)

	store := simulation.NewStore(simulation.DefaultConfig())
	runner := simulation.NewRunner(store, simulation.NewClient(shortenerURL), reg)

	runnerDone := make(chan struct{})
	go func() {
		runner.Run(ctx)
		close(runnerDone)
	}()

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(store, registry),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// Finishes requests in progress, then stops
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("listening on :%s, sending traffic to %s", port, shortenerURL)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-runnerDone
	log.Print("stopped")
}

// newMux maps every route to its handler. Tests use it too, so they go
// through the same routing as the real server.
func newMux(store *simulation.Store, metrics prometheus.Gatherer) *http.ServeMux {
	sim := &simulationHandler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", getHealth)
	mux.Handle("GET /metrics", promhttp.HandlerFor(metrics, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /api/simulation", sim.get)
	mux.HandleFunc("PUT /api/simulation", sim.put)
	return mux
}

func getHealth(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("ok")) // nothing to do if the client is gone
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
