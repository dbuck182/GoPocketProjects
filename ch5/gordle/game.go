package gordle

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Game holds all of the information we need to play a game of gordle.
type Game struct {
	reader      *bufio.Reader
	solution    []rune
	maxAttempts int
}

// New retuns a Game, Which can be used to play
func New(playerInput io.Reader, solution string, maxAttempts int) *Game {
	g := &Game{
		reader:      bufio.NewReader(playerInput),
		solution:    splitToUppercaseCharacters(solution),
		maxAttempts: maxAttempts,
	}
	return g
}

func (g *Game) Play() {
	fmt.Println("Welcome to Gordle!")

	fmt.Printf("Enter a guess:\n")
	asked := 0
	for asked < g.maxAttempts {
		asked += 1
		guess := g.ask()
		if slices.Equal(guess, g.solution) {
			fmt.Printf("🥳 You won! You found it in %d guess(es)! ➥The word was: %s.\n", asked, string(g.solution))
			return
		}

	}
	fmt.Printf("☹️You've lost! The solution was: %s. \n",
		string(g.solution))
}

// errInvalidWordLength is returned when
// the guess has the wrong number of characters
var errInvalidWordLength = fmt.Errorf("invalid guess, word doesn't have the same number of characters as the solution")

// validateGuess ensures the guess is valid enough.
func (g *Game) validateGuess(guess []rune) error {
	if len(guess) != len(g.solution) {
		return fmt.Errorf("expected %d, got %d, %w",
			len(g.solution), len(guess), errInvalidWordLength)
	}
	return nil
}

// splitToUppercaseCharacters is anaive implementation to turn a string into a list of
// characters
func splitToUppercaseCharacters(input string) []rune {
	return []rune(strings.ToUpper(input))
}

// ask reads input until a valid suggestion is made (and returned).
func (g *Game) ask() []rune {
	fmt.Printf("Enter a %d-charachter guess: \n", len(g.solution))

	for {
		playerInput, _, err := g.reader.ReadLine()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr,
				"Gordle failed to read your guess: %s\n", err.Error())
			continue
		}

		guess := splitToUppercaseCharacters(string(playerInput))

		erro := g.validateGuess(guess)
		if erro != nil {
			_, _ = fmt.Fprintf(os.Stderr,
				"Your attempt in invalid%s!\n", err.Error())
		} else {
			return guess
		}
	}
}
