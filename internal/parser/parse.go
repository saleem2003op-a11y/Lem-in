package parser

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lem-in/internal/colony"
)

func Parse(filename string) (*colony.Colony, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	col := colony.NewColony()
	scanner := bufio.NewScanner(file)
	lineNum := 0
	roomMode := true
	var isStart, isEnd bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineNum++

		if line == "" || (strings.HasPrefix(line, "#") && line != "##start" && line != "##end") {
			continue
		}

		if line == "##start" {
			isStart = true
			continue
		}
		if line == "##end" {
			isEnd = true
			continue
		}

		if lineNum == 1 {
			nAnts, err := strconv.Atoi(line)
			if err != nil || nAnts < 1 || nAnts > 100000 {
				return nil, fmt.Errorf("invalid number of ants: %s", line)
			}
			col.NumberOfAnts = nAnts
			continue
		}

		if strings.Contains(line, "-") {
			roomMode = false
		}

		if roomMode {
			err := addRoom(col, line, isStart, isEnd)
			isStart, isEnd = false, false
			if err != nil {
				return nil, err
			}
		} else {
			err := addLink(col, line)
			if err != nil {
				return nil, err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	if err := validateColony(col); err != nil {
		return nil, err
	}

	return col, resolveLinks(col)
}

func addRoom(col *colony.Colony, line string, isStart, isEnd bool) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return fmt.Errorf("invalid room format: %s", line)
	}

	name, xStr, yStr := parts[0], parts[1], parts[2]

	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return fmt.Errorf("invalid room name: %s", name)
	}

	x, err1 := strconv.Atoi(xStr)
	y, err2 := strconv.Atoi(yStr)
	if err1 != nil || err2 != nil {
		return fmt.Errorf("invalid room coordinates: %s", line)
	}

	if _, exists := col.Rooms[name]; exists {
		return fmt.Errorf("duplicate room name: %s", name)
	}

	for _, existingRoom := range col.Rooms {
		if existingRoom.X == x && existingRoom.Y == y {
			return fmt.Errorf("duplicate coordinates (%d, %d) for rooms %s and %s",
				x, y, existingRoom.Name, name)
		}
	}

	room := colony.NewRoom(name, x, y, isStart, isEnd)
	col.Rooms[name] = room
	col.RoomsOrder = append(col.RoomsOrder, room)

	if isStart {
		if col.Start != nil {
			return fmt.Errorf("multiple start rooms found")
		}
		col.Start = room
	}
	if isEnd {
		if col.End != nil {
			return fmt.Errorf("multiple end rooms found")
		}
		col.End = room
	}

	return nil
}

func addLink(col *colony.Colony, line string) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return fmt.Errorf("invalid link format: %s", line)
	}

	room1, room2 := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

	if room1 == room2 {
		return fmt.Errorf("room cannot link to itself: %s", room1)
	}

	col.LinksRaw = append(col.LinksRaw, [2]string{room1, room2})
	return nil
}

func resolveLinks(col *colony.Colony) error {
	for _, link := range col.LinksRaw {
		room1Name, room2Name := link[0], link[1]

		room1, exists1 := col.Rooms[room1Name]
		room2, exists2 := col.Rooms[room2Name]

		if !exists1 {
			return fmt.Errorf("unknown room in link: %s", room1Name)
		}
		if !exists2 {
			return fmt.Errorf("unknown room in link: %s", room2Name)
		}

		room1.Neighbors = append(room1.Neighbors, room2)
		room2.Neighbors = append(room2.Neighbors, room1)
	}
	return nil
}

func validateColony(col *colony.Colony) error {
	if col.Start == nil {
		return fmt.Errorf("no start room found")
	}
	if col.End == nil {
		return fmt.Errorf("no end room found")
	}
	if len(col.Rooms) == 0 {
		return fmt.Errorf("no rooms found")
	}
	return nil
}
