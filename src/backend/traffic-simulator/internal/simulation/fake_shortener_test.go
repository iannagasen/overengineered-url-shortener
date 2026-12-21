package simulation

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeShortener answers like the real shortener API and counts what it got,
// by "METHOD status", e.g. "POST 201".
type fakeShortener struct {
	mu         sync.Mutex
	links      map[string]string // code -> url
	counts     map[string]int
	userAgents map[string]bool
}

func newFakeShortener(t *testing.T) (*fakeShortener, *httptest.Server) {
	t.Helper()
	f := &fakeShortener{links: map[string]string{}, counts: map[string]int{}, userAgents: map[string]bool{}}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", f.shorten)
	mux.HandleFunc("GET /{code}", f.redirect)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return f, server
}

func (f *fakeShortener) shorten(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL *string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == nil ||
		!strings.HasPrefix(*body.URL, "https://example.com/") {
		f.record(r, http.StatusBadRequest)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	code := fmt.Sprintf("c%d", len(f.links))
	f.links[code] = *body.URL
	f.mu.Unlock()

	f.record(r, http.StatusCreated)
	w.Header().Set("Location", "/"+code)
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "originalUrl": *body.URL})
}

func (f *fakeShortener) redirect(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	target, ok := f.links[r.PathValue("code")]
	f.mu.Unlock()

	if !ok {
		f.record(r, http.StatusNotFound)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	f.record(r, http.StatusFound)
	http.Redirect(w, r, target, http.StatusFound)
}

func (f *fakeShortener) record(r *http.Request, status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[fmt.Sprintf("%s %d", r.Method, status)]++
	f.userAgents[r.UserAgent()] = true
}

func (f *fakeShortener) count(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.counts[key]
}

func (f *fakeShortener) sawUserAgent(ua string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.userAgents[ua]
}

func (f *fakeShortener) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.counts {
		n += c
	}
	return n
}
