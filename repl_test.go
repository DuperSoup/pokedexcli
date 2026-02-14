package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "  h  W  l  ",
			expected: []string{"h", "w", "l"},
		},
		{
			input:    "hello, world, low",
			expected: []string{"hello,", "world,", "low"},
		},
	}

	for _, c := range cases {
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test

		actual := cleanInput(c.input) // returns the slice of strings
		if len(actual) != len(c.expected) {
			t.Errorf(
				"length mismatch for input %q: expected %d, got %d",
				c.input,
				len(c.expected),
				len(actual),
			)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf(
					"word mismatch for input %q at index %d: expected %q, got %q",
					c.input,
					i,
					expectedWord,
					word,
				)
			}
		}
	}
}
