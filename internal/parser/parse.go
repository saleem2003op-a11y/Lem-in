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
		return nil, err
	}
	defer file.Close()

	colony := colony.NewColony()
	scanner := bufio.NewScanner(file)
	lineNum := 0
	roomMode := true
	var isStart, isEnd bool
	antsSet := false
	countstrart := 0
	countend := 0
	for scanner.Scan() {
		line := scanner.Text()

		lineNum++
		if line == "" || strings.HasPrefix(line, "#") {
			if line == "##start" {
				countstrart++
				if countstrart > 1 {
					return nil, fmt.Errorf("erorr invalid number of start rooms ")
				}
				isStart = true
			} else if line == "##end" {
				countend++
				if countend > 1 {
					return nil, fmt.Errorf("erorr invalid number of end rooms ")

				}
				isEnd = true

			}
			continue
		}
		if !antsSet {
			nAnts, err := strconv.Atoi(line)
			if err != nil || nAnts < 1 || nAnts > 100000 {
				return nil, fmt.Errorf("erorr invalid case for ants")
			}
			colony.NumberOfAnts = nAnts
			antsSet = true
			continue
		}
		if strings.Contains(line, "-") {
			roomMode = false
		}
		if roomMode {
			err := addRoom(colony, line, isStart, isEnd)
			isStart, isEnd = false, false
			if err != nil {
				return nil, err
			}
		} else {
			err := addLink(colony, line)
			if err != nil {
				return nil, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if colony.Start == nil || colony.End == nil {
		return nil, fmt.Errorf("ERROR: missing start or end room")
	}
	return colony, resolveLinks(colony)
}

func addRoom(col *colony.Colony, line string, isStart, isEnd bool) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return fmt.Errorf("invalid room format: %s", line)
	}
	name, xStr, yStr := parts[0], parts[1], parts[2]
	if name[0] == 'L' || name[0] == '#' {
		return fmt.Errorf("invalid room name: %s", name)
	}
	x, err1 := strconv.Atoi(xStr)
	y, err2 := strconv.Atoi(yStr)
	if err1 != nil || err2 != nil {
		return fmt.Errorf("invalid room coordinates: %s", line)
	}
	if _, exists := col.Rooms[name]; exists {
		return fmt.Errorf("duplicate room: %s", name)
	}
	coordKey := fmt.Sprintf("%s,%s", xStr, yStr)
	if _, exists := col.Coords[coordKey]; exists {
		return fmt.Errorf("duplicate coordinates: %s", coordKey)
	}
	col.Coords[coordKey] = true

	room := &colony.Room{Name: name, X: x, Y: y, IsStart: isStart, IsEnd: isEnd}
	col.Rooms[name] = room
	col.RoomsOrder = append(col.RoomsOrder, room) // preserve order
	if isStart {
		col.Start = room
	} else if isEnd {
		col.End = room
	}
	return nil
}

func addLink(col *colony.Colony, line string) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return fmt.Errorf("invalid link format: %s", line)
	}
	if parts[0] == parts[1] {
		return fmt.Errorf("invalid link: room cannot link to itself: %s", line)
	}
	col.LinksRaw = append(col.LinksRaw, [2]string{parts[0], parts[1]})
	return nil
}

func resolveLinks(col *colony.Colony) error {
	for _, pair := range col.LinksRaw {
		a, b := pair[0], pair[1]
		ra, okA := col.Rooms[a]
		rb, okB := col.Rooms[b]
		if !okA || !okB {
			return fmt.Errorf("invalid link: %s-%s", a, b)
		}
		ra.Neighbors = append(ra.Neighbors, rb)
		rb.Neighbors = append(rb.Neighbors, ra)
	}
	return nil
}
