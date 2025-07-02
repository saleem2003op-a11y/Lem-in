package colony

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Colony struct {
	Ants    int
Rooms   map[string]*Room 
	Start   *Room
	End     *Room
	Tunnels map[string][]string
}

type Room struct {
	Name string
	X, Y int
}

type Ant struct {
	ID      int
	Current *Room
	Target  *Room
}

func CheckFile(filename string) error {
	file, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("ERROR: cannot open file: %v", err)
	}

	data := string(file)
	lines := strings.Split(data, "\n")

	names := Room{}
    colony := Colony{
        Rooms:   make(map[string]*Room), // ✅ fixed
        Tunnels: make(map[string][]string),
    }
	var nextIsStart, nextIsEnd bool

	for i, line := range lines {
		line = strings.TrimSpace(line)
        if i == 0 {
			antss, _ := strconv.Atoi(line)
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

		parts := strings.Fields(line)
		if len(parts) == 3 {
			
			xInt, err1 := strconv.Atoi(parts[1])
			yInt, err2 := strconv.Atoi(parts[2])
			if err1 != nil || err2 != nil {
				return fmt.Errorf("ERROR: invalid coordinates for %s", parts[0])
			}

			room := &Room{Name: parts[0], X: xInt, Y: yInt}
                colony.Rooms[parts[0]] = room
			if nextIsStart {
				colony.Start = room
				nextIsStart = false
			}

			if nextIsEnd {
				colony.End = room
				nextIsEnd = false
			}
                names.Name += parts[0]

			
		}
	}
	fmt.Printf("number of ants: %+v\n", colony.Ants)
	fmt.Printf("number of  room: %+v\n", names.Name)

	fmt.Printf("Start room: %+v\n", colony.Start)
	fmt.Printf("End room: %+v\n", colony.End)
	return nil
}
