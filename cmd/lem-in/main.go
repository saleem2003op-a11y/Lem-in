package main

import (
	"lem-in/internal/parser"
	"lem-in/pkg/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		utils.ThrowErr("Usage: go run . <filename>")
	}
	parser.Parse(os.Args[1])
}
