package pokecache

import "testing"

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

	cache := NewCache()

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
