package graph

import (
	"lem-in/internal/colony"
	"sort"
)

func FindOptimalPaths(col *colony.Colony) [][]*colony.Room {
	allPaths := findAllPaths(col.Start, col.End)
	if len(allPaths) == 0 {
		return nil
	}

	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	bestCombo := findBestPathCombination(allPaths, col)

	sort.Slice(bestCombo, func(i, j int) bool {
		return len(bestCombo[i]) < len(bestCombo[j])
	})

	return bestCombo
}

func findAllPaths(start, end *colony.Room) [][]*colony.Room {
	var allPaths [][]*colony.Room
	queue := [][]*colony.Room{{start}}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		last := path[len(path)-1]

		if last == end {
			pathCopy := make([]*colony.Room, len(path))
			copy(pathCopy, path)
			allPaths = append(allPaths, pathCopy)
			continue
		}

		for _, neighbor := range last.Neighbors {
			if !containsRoom(path, neighbor) || neighbor == end {
				newPath := make([]*colony.Room, len(path))
				copy(newPath, path)
				newPath = append(newPath, neighbor)
				queue = append(queue, newPath)
			}
		}
	}

	return allPaths
}

func findBestPathCombination(allPaths [][]*colony.Room, col *colony.Colony) [][]*colony.Room {
	bestCombo := [][]*colony.Room{}

	var findCombinations func(start int, current [][]*colony.Room, used map[string]bool)

	findCombinations = func(start int, current [][]*colony.Room, used map[string]bool) {
		if len(current) > len(bestCombo) ||
			(len(current) == len(bestCombo) && totalPathLength(current) < totalPathLength(bestCombo)) {
			bestCombo = deepCopyPaths(current)
		}

		for i := start; i < len(allPaths); i++ {
			path := allPaths[i]
			if isPathDisjoint(path, used, col) {
				newUsed := make(map[string]bool)
				for k, v := range used {
					newUsed[k] = v
				}
				for _, room := range path {
					if !room.IsStart && !room.IsEnd {
						newUsed[room.Name] = true
					}
				}

				current = append(current, path)
				findCombinations(i+1, current, newUsed)
				current = current[:len(current)-1]
			}
		}
	}

	findCombinations(0, [][]*colony.Room{}, make(map[string]bool))
	return bestCombo
}

func containsRoom(path []*colony.Room, room *colony.Room) bool {
	for _, r := range path {
		if r == room {
			return true
		}
	}
	return false
}

func isPathDisjoint(path []*colony.Room, used map[string]bool, col *colony.Colony) bool {
	for _, room := range path {
		if room.IsStart || room.IsEnd {
			continue
		}
		if used[room.Name] {
			return false
		}
	}
	return true
}

func totalPathLength(paths [][]*colony.Room) int {
	total := 0
	for _, path := range paths {
		total += len(path)
	}
	return total
}

func deepCopyPaths(paths [][]*colony.Room) [][]*colony.Room {
	result := make([][]*colony.Room, len(paths))
	for i, path := range paths {
		result[i] = make([]*colony.Room, len(path))
		copy(result[i], path)
	}
	return result
}
