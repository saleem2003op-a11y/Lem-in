package main

import (
	"fmt"
	"lem-in/internal/parser"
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
	fmt.Println(newcolony.Rooms["1"])
}
