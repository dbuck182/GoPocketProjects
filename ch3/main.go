package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {

	var path string

	flag.StringVar(&path,
		"path",
		"./testdata/bookworms.json",
		"The path to the json to parse e.g. testdata/test.json")
	flag.Parse()

	bookworms, err := loadBookworms(path)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to load bookworms: %s\n", err)
		os.Exit(1)
	}
	books := findCommonBooks(bookworms)

	for _, book := range books {
		fmt.Println("-", book.Title, "by", book.Author)
	}

	fmt.Println(bookworms)
}
