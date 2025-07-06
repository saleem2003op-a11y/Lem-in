package parser

import (
	"lem-in/internal/colony"
)

func Parse(file string) (colony.ColonyStruct, error) {
	lines := checkFile(file)
	return parseFile(lines)
}
