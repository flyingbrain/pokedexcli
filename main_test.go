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
			input:    "test me again!",
			expected: []string{"test", "me", "again!"},
		},
	}

	for _, c := range cases {
		actual := cleanInputs(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInputs(%q) = %q; want %q", c.input, actual, c.expected)
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("cleanInputs(%q) = %q; want %q", c.input, actual, c.expected)
			}
		}
	}
}
