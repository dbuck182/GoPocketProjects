package main

import "strings"

// hint describes the validity of a character in a word.
type hint byte

// feedback is a list of hints. One per character of the word.
type feedback []hint

const (
	absentCharacter hint = iota
	wrongPosition
	correctPosition
)

// String implements the stringer interface

func (h hint) String() string {
	switch h {
	case absentCharacter:
		return "⬜️"
	case wrongPosition:
		return "🟡"
	case correctPosition:
		return "💚"
	default:
		// This should not be possible
		return "💔"
	}
}

// StringConcat is a naive implementation to build feedback as a string
// it is used only to benchmark it against the strings.Builder version.
func (fb feedback) StringConcat() string {
	var output string
	for _, h := range fb {
		output += h.String()
	}
	return output
}

// String implements the Stringer interface for a slice of hints
func (fb feedback) String() string {
	sb := strings.Builder{}
	for _, h := range fb {
		sb.WriteString(h.String())
	}
	return sb.String()
}
