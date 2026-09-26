package main

import (
	"learngo-pockets/gordle/gordle"
	"os"
)

const maxAttempts = 6

func main() {

	solution := "hello"
	game := gordle.New(os.Stdin, solution, maxAttempts)

	game.Play()
}
