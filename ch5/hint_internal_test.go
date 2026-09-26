package main

import "testing"

func TestFeedbackString(t *testing.T) {
	tt := map[string]struct {
		input    feedback
		expected string
	}{
		"All Correct": {
			feedback{'H', 'e', 'l', 'l', 'o'},
			"💚💚💚💚💚",
		},
	}

	for name, test := range tt {
		t.Run(name, func(t *testing.T) {
			output := test.input.String()

			if output != test.expected {
				t.Errorf("Expected: %v, Got: %v", test.expected, output)
			}
		})
	}
}
