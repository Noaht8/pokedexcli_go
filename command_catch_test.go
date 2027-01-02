package main

import "testing"

func TestIsCaught(t *testing.T) {
	cases := []struct {
		baseExperience int
		roll           int
		expected       bool
	}{
		{baseExperience: 112, roll: 39, expected: true},
		{baseExperience: 112, roll: 40, expected: false},
		{baseExperience: 0, roll: 0, expected: true},
	}

	for _, c := range cases {
		actual := isCaught(c.baseExperience, func(int) int { return c.roll })
		if actual != c.expected {
			t.Errorf("isCaught(%d) with roll %d = %v, want %v", c.baseExperience, c.roll, actual, c.expected)
		}
	}
}
