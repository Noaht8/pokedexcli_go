package main

import (
	"testing"
	"time"

	"github.com/Noaht8/pokedexcli_go/pokecache"
)


func TestAddGet(t *testing.T) {
	cases := []struct {
		key      string
		expected string
	}{
		{
			key:      "https://example.com",
			expected: "testdata",
		},
		{
			key:      "https://example.com/path",
			expected: "moretestdata",
		},
	}

	for _, c := range cases {
		cache := pokecache.NewCache(time.Minute)
		cache.Add(c.key, []byte(c.expected))

		actual, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("Get(%q): key not found", c.key)
			continue
		}
		if string(actual) != c.expected {
			t.Errorf("Get(%q) = %q, want %q", c.key, actual, c.expected)
		}
	}
}



