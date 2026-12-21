package simulation

import (
	"errors"
	"fmt"
)

const MaxRPS = 10

// MaxWeight keeps the sum of the weights far from int overflow.
const MaxWeight = 1000

type Config struct {
	Enabled           bool `json:"enabled"`
	RequestsPerSecond int  `json:"requests_per_second"`
	Mix               Mix  `json:"mix"`
}

type Mix struct {
	Create   int `json:"create"`
	Redirect int `json:"redirect"`
	NotFound int `json:"not_found"`
	Invalid  int `json:"invalid"`
}

func (c Config) Validate() error {
	if c.RequestsPerSecond < 0 || c.RequestsPerSecond > MaxRPS {
		return fmt.Errorf("requests_per_second must be between 0 and %d, got %d", MaxRPS, c.RequestsPerSecond)
	}

	weights := []struct {
		name  string
		value int
	}{
		{"create", c.Mix.Create},
		{"redirect", c.Mix.Redirect},
		{"not_found", c.Mix.NotFound},
		{"invalid", c.Mix.Invalid},
	}

	total := 0
	for _, w := range weights {
		if w.value < 0 || w.value > MaxWeight {
			return fmt.Errorf("mix.%s must be between 0 and %d, got %d", w.name, MaxWeight, w.value)
		}
		total += w.value
	}
	if total == 0 {
		return errors.New("mix weights must not all be zero")
	}

	return nil
}
