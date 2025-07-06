package parser

import (
	"errors"
	"strings"
)

func getRelations(lines []string) (map[string][]string, error) {
	relations := make(map[string][]string)
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if len(line) == 0 || line[0] == '#' {
			continue
		}

		roomTwins := strings.Split(line, "-")
		if len(roomTwins) > 2 {
			return nil, errors.New("Invalid file format")
		} else if len(roomTwins) < 2 {
			continue
		}

		room1 := roomTwins[0]
		room2 := roomTwins[1]

		relations[room1] = append(relations[room1], room2)
		relations[room2] = append(relations[room2], room1)
	}
	return relations, nil
}
