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
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}
	for i, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("test %d: expected: %v, got :%v", i+1, c.expected, actual)
		}
		for j := range actual {
			if c.expected[i] != actual[i] {
				t.Errorf("test %d:\n word: %d, expected %v, got: %v", i+1, j+1, c.expected[i], actual[i])
			}
		}
	}
}
