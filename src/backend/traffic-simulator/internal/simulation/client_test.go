package simulation

import (
	"net/http"
	"testing"
)

func TestClient_Shorten_ReturnsTheNewCode(t *testing.T) {
	fake, server := newFakeShortener(t)
	client := NewClient(server.URL)

	status, code, err := client.Shorten(t.Context(), shortenBody("https://example.com/a"))

	if err != nil || status != http.StatusCreated || code == "" {
		t.Fatalf("Shorten() = %d, %q, %v, want 201 with a code", status, code, err)
	}
	if !fake.sawUserAgent(userAgent) {
		t.Errorf("User-Agent was not %q", userAgent)
	}
}

func TestClient_Shorten_RejectedHasNoCode(t *testing.T) {
	_, server := newFakeShortener(t)
	client := NewClient(server.URL)

	status, code, err := client.Shorten(t.Context(), `{"url":"ftp://example.com"}`)

	if err != nil || status != http.StatusBadRequest || code != "" {
		t.Errorf("Shorten() = %d, %q, %v, want 400 without a code", status, code, err)
	}
}

func TestClient_Resolve_DoesNotFollowTheRedirect(t *testing.T) {
	_, server := newFakeShortener(t)
	client := NewClient(server.URL)
	_, code, _ := client.Shorten(t.Context(), shortenBody("https://example.com/a"))

	// Following it would mean calling example.com, which fails in a test
	status, err := client.Resolve(t.Context(), code)

	if err != nil || status != http.StatusFound {
		t.Errorf("Resolve() = %d, %v, want 302", status, err)
	}
}

func TestClient_Resolve_UnknownCodeIsNotFound(t *testing.T) {
	_, server := newFakeShortener(t)
	client := NewClient(server.URL)

	status, err := client.Resolve(t.Context(), "missing1")

	if err != nil || status != http.StatusNotFound {
		t.Errorf("Resolve() = %d, %v, want 404", status, err)
	}
}

func TestClient_Shorten_UnreachableShortenerIsAnError(t *testing.T) {
	client := NewClient("http://127.0.0.1:1") // nothing listens on port 1

	if _, _, err := client.Shorten(t.Context(), shortenBody("https://example.com/a")); err == nil {
		t.Error("Shorten() error = nil, want a connection error")
	}
}
