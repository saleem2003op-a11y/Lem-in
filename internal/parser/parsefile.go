package parser

import (
	"fmt"
	"lem-in/internal/colony"
	"lem-in/pkg/utils"
	"strconv"
	"strings"
)

func parseFile(lines []string) (colony.ColonyStruct, error) {
	colony := colony.ColonyStruct{
		Rooms: make(map[string]*colony.RoomStruct),
	}
	var nextIsStart, nextIsEnd bool

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 {
			antss, err := strconv.Atoi(line)
			if err != nil || antss < 1 {
				utils.ThrowErr("Invalid ant count")
			}
			colony.Ants = antss
		}
		if line == "##start" {
			nextIsStart = true
			continue
		}

		if line == "##end" {
			nextIsEnd = true
			continue
		}

		if line[0] == '#' {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 3 {

			xInt, err1 := strconv.Atoi(parts[1])
			yInt, err2 := strconv.Atoi(parts[2])
			if err1 != nil || err2 != nil {
				utils.ThrowErr("ERROR: invalid coordinates for " + parts[0])
			}

			room := newRoom(parts[0], xInt, yInt)
			colony.Rooms[parts[0]] = room
			if nextIsStart {
				colony.Start = room
				nextIsStart = false
			}

			if nextIsEnd {
				colony.End = room
				nextIsEnd = false
			}

		}
	}

	fmt.Printf("number of ants: %+v\n", colony.Ants)
	fmt.Printf("number of  room: %+v\n", len(colony.Rooms))
	fmt.Printf("Start room: %+v\n", colony.Start)
	fmt.Printf("End room: %+v\n", colony.End)
	return colony, nil
}

func newRoom(name string, x, y int) *colony.RoomStruct {
	return &colony.RoomStruct{Name: name, X: x, Y: y}
}
