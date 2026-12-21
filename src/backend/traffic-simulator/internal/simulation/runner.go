package simulation

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Runner sends requests to the shortener at the rate and mix of the current
// Config. It reads the Store before every request, so a PUT takes effect
// right away.
type Runner struct {
	store   *Store
	client  *Client
	codes   *codeRing
	metrics *metrics
	rand    *rand.Rand // only used by the Run goroutine: rand.Rand is not safe for concurrent use
	idle    time.Duration
}

// NewRunner also registers the simulator's metrics in reg.
func NewRunner(store *Store, client *Client, reg prometheus.Registerer) *Runner {
	codes := newCodeRing(1000)
	return &Runner{
		store:   store,
		client:  client,
		codes:   codes,
		metrics: newMetrics(reg, store, codes),
		rand:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		idle:    500 * time.Millisecond, // how often to look at the config while disabled
	}
}

// request is one planned request: what to send, decided before sending.
type request struct {
	kind RequestType
	body string // for Create and Invalid
	code string // for Redirect and NotFound
}

// Run sends requests until ctx is cancelled, then waits for the ones in flight.
func (r *Runner) Run(ctx context.Context) {
	var inFlight sync.WaitGroup
	defer inFlight.Wait()

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(r.wait(r.store.Get())):
		}

		cfg := r.store.Get() // again: it may have changed while waiting
		if !active(cfg) {
			continue
		}
		req := r.plan(cfg.Mix)
		// Each request in its own goroutine, so a slow answer does not slow the rate
		inFlight.Go(func() { r.send(ctx, req) })
	}
}

func active(cfg Config) bool {
	return cfg.Enabled && cfg.RequestsPerSecond > 0
}

func (r *Runner) wait(cfg Config) time.Duration {
	if !active(cfg) {
		return r.idle
	}
	return time.Second / time.Duration(cfg.RequestsPerSecond)
}

// plan picks the next request. It runs only in the Run goroutine, the one
// owner of r.rand.
func (r *Runner) plan(mix Mix) request {
	kind := mix.Pick(r.rand)
	if kind == Redirect {
		if code, ok := r.codes.Random(r.rand); ok {
			return request{kind: Redirect, code: code}
		}
		kind = Create // nothing to redirect to yet
	}

	switch kind {
	case Create:
		return request{kind: Create, body: shortenBody(randomURL(r.rand))}
	case NotFound:
		return request{kind: NotFound, code: fmt.Sprintf("missing%d", r.rand.IntN(1_000_000))}
	default:
		return request{kind: Invalid, body: invalidBodies[r.rand.IntN(len(invalidBodies))]}
	}
}

func (r *Runner) send(ctx context.Context, req request) {
	start := time.Now()
	var status int
	var err error
	switch req.kind {
	case Create, Invalid:
		var code string
		status, code, err = r.client.Shorten(ctx, req.body)
		if code != "" {
			r.codes.Add(code)
		}
	default:
		status, err = r.client.Resolve(ctx, req.code)
	}

	if ctx.Err() != nil {
		return // shutting down: not a real result
	}
	r.metrics.observe(req.kind, status, err, time.Since(start))
	if err != nil {
		log.Printf("%s request failed: %v", req.kind, err)
	}
}
