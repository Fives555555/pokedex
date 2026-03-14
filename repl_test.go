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
			input:    "   ",
			expected: []string{},
		},
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "      HeLlO there     ",
			expected: []string{"hello", "there"},
		},
		{
			input:    "   Horizon    forbiddeN     WEST",
			expected: []string{"horizon", "forbidden", "west"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Incorrect length. Expected: %v, Actual: %v",
				len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Incorrect word. Expected: %v, Actual: %v",
					expectedWord, word)
			}
		}
	}
}
