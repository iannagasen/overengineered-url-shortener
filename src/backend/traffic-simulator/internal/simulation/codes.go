package simulation

import (
	"math/rand/v2"
	"sync"
)

// codeRing keeps the most recently created short codes, so redirects hit links
// that exist. When full, a new code replaces the oldest one.
type codeRing struct {
	mu    sync.Mutex // guards codes and next
	codes []string
	next  int // where the next code goes once the ring is full
}

func newCodeRing(capacity int) *codeRing {
	return &codeRing{codes: make([]string, 0, capacity)}
}

func (c *codeRing) Add(code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.codes) < cap(c.codes) {
		c.codes = append(c.codes, code)
		return
	}
	c.codes[c.next] = code
	c.next = (c.next + 1) % len(c.codes)
}

// Random returns one of the codes, or false when there are none yet.
func (c *codeRing) Random(r *rand.Rand) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.codes) == 0 {
		return "", false
	}
	return c.codes[r.IntN(len(c.codes))], true
}

func (c *codeRing) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.codes)
}
