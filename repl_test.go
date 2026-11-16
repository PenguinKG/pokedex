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
			input:    "       hola, chiquita ",
			expected: []string{"hola,", "chiquita"},
		},
		{
			input:    "  now here's a story all about how",
			expected: []string{"now", "here's", "a", "story", "all", "about", "how"},
		},
		{
			input:    "  H o la bebe",
			expected: []string{"h", "o", "la", "bebe"},
		},
		{
			input:    "El sus de B El Air    ",
			expected: []string{"el", "sus", "de", "b", "el", "air"},
		},
		{
			input:    " Mat ysito Fl0w BaKno   ",
			expected: []string{"mat", "ysito", "fl0w", "bakno"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Num words: %d; want %d", len(actual), len(c.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Word Number %d: %s; want %s", i, word, expectedWord)
			}

		}
	}
}
