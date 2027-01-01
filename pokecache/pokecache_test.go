package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {

	cases := []struct {
		key      string
		inputs   []string // added in order
		expected string
		found    bool
	}{
		{
			key:      "pikachu",
			inputs:   []string{"electric"},
			expected: "electric",
			found:    true,
		},
		{
			key:      "squirtle",
			inputs:   []string{"water"},
			expected: "water",
			found:    true,
		},
		{
			key:      "eevee",
			inputs:   []string{"normal", "fire"}, // the second replaces the first
			expected: "fire",
			found:    true,
		},
		{
			key:      "mewtwo",
			inputs:   []string{}, // never added
			expected: "",
			found:    false,
		},
	}

	cache := NewCache(time.Minute)

	// Add everything first, so all keys share the same cache
	for _, c := range cases {
		for _, input := range c.inputs {
			cache.Add(c.key, []byte(input))
		}
	}

	// Then check that no key overwrote another
	for _, c := range cases {
		actual, ok := cache.Get(c.key)
		if ok != c.found {
			t.Errorf("Get(%q) found = %v, want %v", c.key, ok, c.found)
			continue
		}
		if string(actual) != c.expected {
			t.Errorf("Get(%q) = %q, want %q", c.key, actual, c.expected)
		}
	}
}


func TestFreshEntryStays(t *testing.T) {
	cache := NewCache(time.Minute)
	cache.Add("pikachu", []byte("electric"))

	if _, ok := cache.Get("pikachu"); !ok {
		t.Errorf("expected fresh entry to be available")
	}
}

func TestOldEntryIsReaped(t *testing.T) {
	const interval = 10 * time.Millisecond
	cache := NewCache(interval)
	cache.Add("pikachu", []byte("electric"))

	// Poll instead of sleeping once, since ticks can run late
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("pikachu"); !ok {
			return // removed, so the test passes
		}
		time.Sleep(interval)
	}

	t.Errorf("expected old entry to be removed")
}
