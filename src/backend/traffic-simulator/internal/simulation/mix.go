package simulation

import "math/rand/v2"

// RequestType is one kind of request the runner sends to the shortener.
type RequestType string

const (
	Create   RequestType = "create"    // POST a valid URL: 201
	Redirect RequestType = "redirect"  // GET a code that exists: 302
	NotFound RequestType = "not_found" // GET a code that does not exist: 404
	Invalid  RequestType = "invalid"   // POST a bad URL: 400
)

// Pick returns a request type at random, each with a chance proportional to
// its weight. The mix must be valid: Validate makes sure at least one weight
// is above 0.
func (m Mix) Pick(r *rand.Rand) RequestType {
	n := r.IntN(m.Create + m.Redirect + m.NotFound + m.Invalid)
	switch {
	case n < m.Create:
		return Create
	case n < m.Create+m.Redirect:
		return Redirect
	case n < m.Create+m.Redirect+m.NotFound:
		return NotFound
	default:
		return Invalid
	}
}
