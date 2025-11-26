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
		// add more cases here
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("lenght %d is not match", len(actual))
			t.Fail()
		}

		for j := range actual {
			word := actual[j]
			expected := c.expected[j]
			if word != expected {
				t.Errorf("word: %s is not match but exp is %s", word, expected)
				t.Fail()
			}

		}
	}
}
