package parser

import (
	"fmt"
	"lem-in/internal/colony"
	"lem-in/pkg/utils"
	"strconv"
	"strings"
)

func parseFile(lines []string) (colony.ColonyStruct, error) {
	resultColony := colony.ColonyStruct{
		Rooms: make(map[string]*colony.RoomStruct),
	}
	var nextIsStart, nextIsEnd bool
	relations, err := getRelations(lines)
	if err != nil {
		return resultColony, err
	}

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 {
			antss, err := strconv.Atoi(line)
			if err != nil || antss < 1 {
				utils.ThrowErr("Invalid ant count")
			}
			resultColony.Ants = antss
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
			resultColony.Rooms[parts[0]] = room
			if nextIsStart {
				resultColony.Start = room
				nextIsStart = false
			}

			if nextIsEnd {
				resultColony.End = room
				nextIsEnd = false
			}

		}
	}

	for roomName, neighborNames := range relations {
		room, exists := resultColony.Rooms[roomName]
		if !exists {
			return resultColony, fmt.Errorf("room %s not found", roomName)
		}

		for _, neighborName := range neighborNames {
			neighbor, exists := resultColony.Rooms[neighborName]
			if !exists {
				return resultColony, fmt.Errorf("neighbor room %s not found", neighborName)
			}
			room.Neighbors = append(room.Neighbors, neighbor)
		}
	}

	// fmt.Printf("number of ants: %+v\n", resultColony.Ants)
	// fmt.Printf("number of  room: %+v\n", len(resultColony.Rooms))
	// fmt.Printf("Start room: %+v\n", resultColony.Start)
	// fmt.Printf("End room: %+v\n", resultColony.End)
	// fmt.Printf("Relations: %+v", resultColony.Rooms)
	return resultColony, nil
}

func newRoom(name string, x, y int) *colony.RoomStruct {
	return &colony.RoomStruct{
		Name:      name,
		X:         x,
		Y:         y,
		Neighbors: make([]*colony.RoomStruct, 0),
	}
}
