package simulation

import "sync"

// DefaultConfig is what the simulator starts with: off, with the same mix as
// scripts/generate-traffic.sh.
func DefaultConfig() Config {
	return Config{
		Enabled:           false,
		RequestsPerSecond: 5,
		Mix:               Mix{Create: 20, Redirect: 55, NotFound: 15, Invalid: 10},
	}
}

// Store holds the current Config. It is safe to use from many goroutines.
type Store struct {
	mu     sync.Mutex // guards config
	config Config
}

func NewStore(initial Config) *Store {
	return &Store{config: initial}
}

func (s *Store) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

// Set replaces the config if it is valid. An invalid config leaves the
// current one unchanged.
func (s *Store) Set(c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = c
	return nil
}
