package main

import (
	"fmt"
	"lem-in/internal/parser"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}
	lines := parser.CheckFile(os.Args[1])
	parser.ParseFile(lines)
}
