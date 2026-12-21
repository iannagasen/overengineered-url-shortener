package simulation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// newTestRunner returns a Runner aimed at baseURL, with its own metrics registry.
func newTestRunner(store *Store, baseURL string) *Runner {
	runner := NewRunner(store, NewClient(baseURL), prometheus.NewRegistry())
	runner.rand = seeded()
	runner.idle = 10 * time.Millisecond
	return runner
}

// runFor runs a Runner against the fake shortener for d, then stops it and
// waits until Run has returned.
func runFor(t *testing.T, cfg Config, d time.Duration) (*fakeShortener, *Runner) {
	t.Helper()
	fake, server := newFakeShortener(t)
	store := NewStore(DefaultConfig())
	if err := store.Set(cfg); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	runner := newTestRunner(store, server.URL)

	ctx, cancel := context.WithTimeout(t.Context(), d)
	defer cancel()
	runner.Run(ctx) // returns once ctx is done and all requests have finished
	return fake, runner
}

func TestRunner_Disabled_SendsNothing(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false

	fake, _ := runFor(t, cfg, 300*time.Millisecond)

	if got := fake.total(); got != 0 {
		t.Errorf("sent %d requests, want 0", got)
	}
}

func TestRunner_ZeroRPS_SendsNothing(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: 0, Mix: Mix{Create: 1}}

	fake, _ := runFor(t, cfg, 300*time.Millisecond)

	if got := fake.total(); got != 0 {
		t.Errorf("sent %d requests, want 0", got)
	}
}

func TestRunner_SendsAboutTheConfiguredRate(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1}}

	fake, _ := runFor(t, cfg, time.Second)

	// 10 per second, with room for a slow test machine
	if got := fake.count("POST 201"); got < 5 || got > MaxRPS {
		t.Errorf("sent %d creates in 1s, want about %d", got, MaxRPS)
	}
}

func TestRunner_RedirectsCodesItCreated(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1, Redirect: 1}}

	fake, _ := runFor(t, cfg, time.Second)

	if fake.count("POST 201") == 0 || fake.count("GET 302") == 0 {
		t.Errorf("counts = %v, want both creates and redirects", fake.counts)
	}
	if got := fake.count("GET 404"); got != 0 {
		t.Errorf("%d redirects hit an unknown code, want 0", got)
	}
}

func TestRunner_RedirectWithoutCodesCreatesFirst(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Redirect: 1}}

	fake, _ := runFor(t, cfg, 500*time.Millisecond)

	if got := fake.count("POST 201"); got != 1 {
		t.Errorf("created %d links, want exactly 1 (then only redirects)", got)
	}
	if fake.count("GET 302") == 0 {
		t.Errorf("counts = %v, want redirects", fake.counts)
	}
}

func TestRunner_SendsEachRequestType(t *testing.T) {
	tests := []struct {
		mix  Mix
		want string
	}{
		{Mix{NotFound: 1}, "GET 404"},
		{Mix{Invalid: 1}, "POST 400"},
	}

	for _, tt := range tests {
		t.Run(strings.ReplaceAll(tt.want, " ", "_"), func(t *testing.T) {
			cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: tt.mix}

			fake, _ := runFor(t, cfg, 500*time.Millisecond)

			if got := fake.count(tt.want); got == 0 || got != fake.total() {
				t.Errorf("counts = %v, want only %s", fake.counts, tt.want)
			}
		})
	}
}

func TestRunner_PicksUpConfigChanges(t *testing.T) {
	fake, server := newFakeShortener(t)
	store := NewStore(DefaultConfig()) // disabled
	runner := newTestRunner(store, server.URL)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		runner.Run(ctx)
		close(done)
	}()

	time.Sleep(100 * time.Millisecond)
	if got := fake.total(); got != 0 {
		t.Fatalf("sent %d requests while disabled, want 0", got)
	}

	if err := store.Set(Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1}}); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	cancel()
	<-done

	if fake.total() == 0 {
		t.Error("sent nothing after enabling, want requests")
	}
}

func TestRandomURL_IsValidForTheShortener(t *testing.T) {
	r := seeded()
	for range 1000 {
		u := randomURL(r)
		if !strings.HasPrefix(u, "https://example.com/page/") || len(u) > 3100 {
			t.Fatalf("randomURL() = %.80s... (%d chars), want an https://example.com URL", u, len(u))
		}
	}
}

func TestRunner_CountsRequestsByTypeAndStatus(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1, NotFound: 1, Invalid: 1}}

	fake, runner := runFor(t, cfg, time.Second)

	for _, tt := range []struct {
		kind, status, seen string
	}{
		{"create", "201", "POST 201"},
		{"not_found", "404", "GET 404"},
		{"invalid", "400", "POST 400"},
	} {
		got := testutil.ToFloat64(runner.metrics.requests.WithLabelValues(tt.kind, tt.status))
		if want := float64(fake.count(tt.seen)); got != want || got == 0 {
			t.Errorf("simulator_requests_total{type=%q,status=%q} = %v, want %v (what the shortener saw)", tt.kind, tt.status, got, want)
		}
	}
}

func TestRunner_CountsUnreachableShortenerAsError(t *testing.T) {
	store := NewStore(Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{NotFound: 1}})
	runner := newTestRunner(store, "http://127.0.0.1:1") // nothing listens on port 1

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	runner.Run(ctx)

	if got := testutil.ToFloat64(runner.metrics.requests.WithLabelValues("not_found", "error")); got == 0 {
		t.Error(`simulator_requests_total{status="error"} = 0, want the failed requests counted`)
	}
}

func TestRunner_TargetRateGauge(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{"disabled", Config{Enabled: false, RequestsPerSecond: 7, Mix: Mix{Create: 1}}, "0"},
		{"enabled", Config{Enabled: true, RequestsPerSecond: 7, Mix: Mix{Create: 1}}, "7"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			NewRunner(NewStore(tt.cfg), NewClient("http://unused"), reg)

			want := "# HELP simulator_target_requests_per_second Configured request rate, 0 while disabled.\n" +
				"# TYPE simulator_target_requests_per_second gauge\n" +
				"simulator_target_requests_per_second " + tt.want + "\n"
			if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "simulator_target_requests_per_second"); err != nil {
				t.Error(err)
			}
		})
	}
}
