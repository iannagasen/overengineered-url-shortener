package simulation

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// randomURL returns a valid URL of varying length, skewed like real traffic:
// mostly short, a few long, rarely huge. Same spread as
// scripts/generate-traffic.sh, so every shortener.url.length bucket
// (50, 100, 200, 500, 1000, 2000) gets values.
func randomURL(r *rand.Rand) string {
	var padding int
	switch roll := r.IntN(100); {
	case roll < 60:
		padding = r.IntN(15) // ~30 to 50 chars
	case roll < 85:
		padding = 20 + r.IntN(150) // ~50 to 200
	case roll < 95:
		padding = 170 + r.IntN(300) // ~200 to 500
	case roll < 99:
		padding = 470 + r.IntN(1500) // ~500 to 2000
	default:
		padding = 2000 + r.IntN(1000) // above the largest bucket
	}
	return fmt.Sprintf("https://example.com/page/%d?ref=%s", r.IntN(32768), strings.Repeat("a", padding))
}

// invalidBodies are request bodies the shortener rejects, at least one per
// rejection reason.
var invalidBodies = []string{
	`{"url":null}`,                  // blank
	`{"url":"   "}`,                 // blank
	`{"url":"not a url"}`,           // malformed
	`{"url":"https://"}`,            // malformed
	`{"url":"example.com"}`,         // missing_scheme
	`{"url":"ftp://example.com"}`,   // unsupported_scheme
	`{"url":"javascript:alert(1)"}`, // unsupported_scheme
	`{"url":"http://exa_mple.com"}`, // invalid_host
}
