package gordle

import "fmt"

// Game holds all of the information we need to play a game of gordle.
type Game struct {
}

// New retuns a Game, Which can be used to play
func New() *Game {
	g := &Game{}
	return g
}

func (g *Game) Play() {
	fmt.Println("Welcome to Gordle!")

	fmt.Printf("Enter a guess:\n")
}
