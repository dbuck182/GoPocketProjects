package main

import "fmt"

func main() {
	var name string
	fmt.Print("Enter your course name: ")

	fmt.Scanln(&name)

	fmt.Printf("Okay I will look for tee times at: %s", name)
}
