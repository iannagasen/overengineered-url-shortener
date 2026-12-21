package simulation

import (
	"math"
	"math/rand/v2"
	"testing"
)

// seeded returns a rand.Rand that gives the same numbers on every run.
func seeded() *rand.Rand {
	return rand.New(rand.NewPCG(1, 2))
}

func TestMix_Pick_FollowsTheWeights(t *testing.T) {
	mix := Mix{Create: 1, Redirect: 2, NotFound: 3, Invalid: 4}
	r := seeded()
	const picks = 100_000

	counts := map[RequestType]int{}
	for range picks {
		counts[mix.Pick(r)]++
	}

	want := map[RequestType]float64{Create: 0.1, Redirect: 0.2, NotFound: 0.3, Invalid: 0.4}
	for kind, share := range want {
		got := float64(counts[kind]) / picks
		if math.Abs(got-share) > 0.01 {
			t.Errorf("%s picked %.3f of the time, want %.3f", kind, got, share)
		}
	}
}

func TestMix_Pick_NeverPicksAZeroWeight(t *testing.T) {
	tests := []struct {
		mix  Mix
		want RequestType
	}{
		{Mix{Create: 5}, Create},
		{Mix{Redirect: 5}, Redirect},
		{Mix{NotFound: 5}, NotFound},
		{Mix{Invalid: 5}, Invalid},
	}

	for _, tt := range tests {
		t.Run(string(tt.want), func(t *testing.T) {
			r := seeded()
			for range 1000 {
				if got := tt.mix.Pick(r); got != tt.want {
					t.Fatalf("Pick() = %s, want only %s", got, tt.want)
				}
			}
		})
	}
}
