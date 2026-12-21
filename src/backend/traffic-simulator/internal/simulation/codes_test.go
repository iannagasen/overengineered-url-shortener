package simulation

import (
	"slices"
	"testing"
)

func TestCodeRing_Random_IsEmptyAtFirst(t *testing.T) {
	ring := newCodeRing(3)

	if code, ok := ring.Random(seeded()); ok {
		t.Errorf("Random() = %q, true, want false", code)
	}
}

func TestCodeRing_Add_ReplacesTheOldestWhenFull(t *testing.T) {
	ring := newCodeRing(3)

	for _, code := range []string{"a", "b", "c", "d", "e"} {
		ring.Add(code)
	}

	if got := ring.Len(); got != 3 {
		t.Fatalf("Len() = %d, want 3", got)
	}
	// a and b were the oldest, so they are gone
	if got, want := slices.Sorted(slices.Values(ring.codes)), []string{"c", "d", "e"}; !slices.Equal(got, want) {
		t.Errorf("codes = %v, want %v", got, want)
	}
}

func TestCodeRing_Random_ReturnsAStoredCode(t *testing.T) {
	ring := newCodeRing(3)
	ring.Add("a")
	ring.Add("b")
	r := seeded()

	for range 100 {
		code, ok := ring.Random(r)
		if !ok || (code != "a" && code != "b") {
			t.Fatalf("Random() = %q, %v, want a or b", code, ok)
		}
	}
}
