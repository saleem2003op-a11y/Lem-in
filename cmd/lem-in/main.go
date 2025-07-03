package main

import (
	"fmt"
	"lem-in/internal/colony"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}
	if err := colony.CheckFile(os.Args[1]); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
