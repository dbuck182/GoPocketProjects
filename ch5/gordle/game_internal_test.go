package gordle

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestGameAsk(t *testing.T) {
	tt := map[string]struct {
		input string
		want  []rune
	}{
		"5 characters in english": {
			input: "HELLO",
			want:  []rune("HELLO"),
		},
		"5 characters in arabic": {
			input: "مرحبا",
			want:  []rune("مرحبا"),
		},
		"5 characters in japanese": {
			input: "こんにちは",
			want:  []rune("こんにちは"),
		},
		"3 characters in japanese": {
			input: "こんに\nこんにちは",
			want:  []rune("こんにちは"),
		},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			g := New(strings.NewReader(tc.input), string(tc.want), 0)

			got := g.ask()
			if !slices.Equal(got, tc.want) {
				t.Errorf("got = %v, want %v", string(got), string(tc.want))
			}
		})
	}

}

func TestValidateGuess(t *testing.T) {
	tt := map[string]struct {
		input []rune
		want  error
	}{
		"nominal": {
			input: []rune("GUESS"),
			want:  nil,
		},
		"too long": {
			input: []rune("POCKET"),
			want:  errInvalidWordLength,
		},
		"empty": {
			input: []rune(""),
			want:  errInvalidWordLength,
		},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			g := New(nil, "", 0)

			err := g.validateGuess(tc.input)

			if !errors.Is(err, tc.want) {
				t.Errorf("[%c]Expected error: %q and got error: %q", tc.input, tc.want, err)
			}
		})
	}
}
