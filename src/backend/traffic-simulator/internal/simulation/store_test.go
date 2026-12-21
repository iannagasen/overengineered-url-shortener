package simulation

import (
	"sync"
	"testing"
)

func TestDefaultConfig_IsValid(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Errorf("DefaultConfig() is invalid: %v", err)
	}
}

func TestStore_Get_ReturnsInitialConfig(t *testing.T) {
	store := NewStore(DefaultConfig())

	if got, want := store.Get(), DefaultConfig(); got != want {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}
}

func TestStore_Set_ReplacesConfigWhenValid(t *testing.T) {
	store := NewStore(DefaultConfig())
	want := Config{Enabled: true, RequestsPerSecond: 2, Mix: Mix{Create: 1}}

	if err := store.Set(want); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if got := store.Get(); got != want {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}
}

func TestStore_Set_KeepsOldConfigWhenInvalid(t *testing.T) {
	store := NewStore(DefaultConfig())

	if err := store.Set(Config{RequestsPerSecond: -1}); err == nil {
		t.Fatal("Set() error = nil, want an error")
	}
	if got, want := store.Get(), DefaultConfig(); got != want {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}
}

// Only meaningful with -race: fails if Get and Set ever touch config unlocked.
func TestStore_ConcurrentGetAndSet(t *testing.T) {
	store := NewStore(DefaultConfig())
	var wg sync.WaitGroup

	for i := range 50 {
		wg.Go(func() {
			// Errorf, not Fatalf: Fatalf must not be called from another goroutine
			if err := store.Set(Config{RequestsPerSecond: i % (MaxRPS + 1), Mix: Mix{Create: 1}}); err != nil {
				t.Errorf("Set() error = %v", err)
			}
		})
		wg.Go(func() { store.Get() })
	}
	wg.Wait()
}
