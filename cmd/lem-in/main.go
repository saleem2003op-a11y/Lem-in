package main

import (
	"fmt"
	"os"

	"lem-in/internal/output"
	"lem-in/internal/parser"
	"lem-in/internal/solver"
	"lem-in/pkg/utils"
)

func main() {
	if len(os.Args) != 2 {
		utils.ThrowErr("Usage: go run . <filename>")
	}

	filename := os.Args[1]

	colony, err := parser.Parse(filename)
	if err != nil {
		utils.ThrowErr(fmt.Sprintf("Failed to parse input: %v", err))
	}

	pathsFound := solver.FindAllPaths(colony)
	if len(pathsFound) == 0 {
		utils.ThrowErr("no path found")
	}

	output.PrintOutput(colony, pathsFound, filename)
}
