package simulation

import (
	"context"
	"strings"
	"testing"
	"time"
)

// runFor runs a Runner against the fake shortener for d, then stops it and
// waits until Run has returned.
func runFor(t *testing.T, cfg Config, d time.Duration) *fakeShortener {
	t.Helper()
	fake, server := newFakeShortener(t)
	store := NewStore(DefaultConfig())
	if err := store.Set(cfg); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	runner := NewRunner(store, NewClient(server.URL))
	runner.rand = seeded()
	runner.idle = 10 * time.Millisecond

	ctx, cancel := context.WithTimeout(t.Context(), d)
	defer cancel()
	runner.Run(ctx) // returns once ctx is done and all requests have finished
	return fake
}

func TestRunner_Disabled_SendsNothing(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false

	fake := runFor(t, cfg, 300*time.Millisecond)

	if got := fake.total(); got != 0 {
		t.Errorf("sent %d requests, want 0", got)
	}
}

func TestRunner_ZeroRPS_SendsNothing(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: 0, Mix: Mix{Create: 1}}

	fake := runFor(t, cfg, 300*time.Millisecond)

	if got := fake.total(); got != 0 {
		t.Errorf("sent %d requests, want 0", got)
	}
}

func TestRunner_SendsAboutTheConfiguredRate(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1}}

	fake := runFor(t, cfg, time.Second)

	// 10 per second, with room for a slow test machine
	if got := fake.count("POST 201"); got < 5 || got > MaxRPS {
		t.Errorf("sent %d creates in 1s, want about %d", got, MaxRPS)
	}
}

func TestRunner_RedirectsCodesItCreated(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1, Redirect: 1}}

	fake := runFor(t, cfg, time.Second)

	if fake.count("POST 201") == 0 || fake.count("GET 302") == 0 {
		t.Errorf("counts = %v, want both creates and redirects", fake.counts)
	}
	if got := fake.count("GET 404"); got != 0 {
		t.Errorf("%d redirects hit an unknown code, want 0", got)
	}
}

func TestRunner_RedirectWithoutCodesCreatesFirst(t *testing.T) {
	cfg := Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Redirect: 1}}

	fake := runFor(t, cfg, 500*time.Millisecond)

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

			fake := runFor(t, cfg, 500*time.Millisecond)

			if got := fake.count(tt.want); got == 0 || got != fake.total() {
				t.Errorf("counts = %v, want only %s", fake.counts, tt.want)
			}
		})
	}
}

func TestRunner_PicksUpConfigChanges(t *testing.T) {
	fake, server := newFakeShortener(t)
	store := NewStore(DefaultConfig()) // disabled
	runner := NewRunner(store, NewClient(server.URL))
	runner.idle = 10 * time.Millisecond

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

	store.Set(Config{Enabled: true, RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1}})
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
