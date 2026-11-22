package main

import (
	"time"

	"github.com/dbuck182/GoPocketProjects/greetings"
)

func main() {
	greetings.SayHello("Drew")

	go greetings.SayHello("Sam")

	go greetings.SayHello("Brendan")
	time.Sleep(time.Second)
}
