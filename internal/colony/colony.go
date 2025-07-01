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
colony := Colony{}

	var nextIsStart bool

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "##start" {
			nextIsStart = true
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

			if nextIsStart {
				colony.Start = room
				nextIsStart = false
			}

	
		}
	}

	fmt.Printf("Start room: %+v\n", colony.Start)
	return nil
}
