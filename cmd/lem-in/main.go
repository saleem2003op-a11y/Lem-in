package main

import (
	"fmt"
	"lem-in/internal/parser"
	"lem-in/internal/solver"
	"lem-in/pkg/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		utils.ThrowErr("Usage: go run . <filename>")
	}

	newcolony, err := parser.Parse(os.Args[1])
	if err != nil {
		utils.ThrowErr(err)
	}

	// ✅ Call BFS here
	if newcolony.Start == nil || newcolony.End == nil {
		utils.ThrowErr("Start or End room not found")
	}

	path := solver.BFS(newcolony.Start, newcolony.End)

	if path == nil {
		utils.ThrowErr("No path found from Start to End")
	}

	// ✅ Print the path to verify it
	fmt.Print("Shortest path: ")
	for i, rooms := range path {
		for _, room := range rooms {
			fmt.Print(room.Name, " ")
		}
		fmt.Print("--", i)
		fmt.Println()
	}

	// TODO: Here you can add your ant simulation
}


