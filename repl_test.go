package main

import "testing"

func TestCleanInput(t *testing.T) {
	// ...

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
		{
			input:    "  Charmander Bulbasaur PIKACHU  ",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actule := cleanInput(c.input)
		if len(actule) != len(c.expected) {
			t.Errorf("Length of Your array %v Are Not Equale the expect Length %v", actule, c.expected)
		}

		for i := range actule {
			word := actule[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Word %v Not Match Expect Wrod %v", word, expectedWord)
			}
		}
	}
}
