package solver

import (
	"lem-in/internal/colony"
	"sort"
)

// FindAllPaths returns the best combination of node-disjoint paths,
// preferring combinations with more paths, even if they're longer.
// Among combinations with equal size, prefers shorter total length.
func FindAllPaths(col *colony.Colony) [][]*colony.Room {
	var allPaths [][]*colony.Room
	queue := [][]*colony.Room{{col.Start}}

	// Step 1: BFS  collect all paths
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		last := path[len(path)-1]

		if last == col.End {
			allPaths = append(allPaths, path)
			continue
		}

		for _, neighbor := range last.Neighbors {
			if !contains(path, neighbor) || neighbor == col.End {
				newPath := append([]*colony.Room{}, path...)
				newPath = append(newPath, neighbor)
				queue = append(queue, newPath)
			}
		}
	}

	// Step 2: sort all paths by length ASC (optional but helps with tie-breaking)
	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	// Step 3: Try all combinations that maximize number of disjoint paths
	bestCombo := [][]*colony.Room{}
	var tryCombos func(start int, current [][]*colony.Room, used map[string]bool)

	tryCombos = func(start int, current [][]*colony.Room, used map[string]bool) {
		// if current is better than bestCombo, update
		if len(current) > len(bestCombo) ||
			(len(current) == len(bestCombo) && totalLength(current) < totalLength(bestCombo)) {
			bestCombo = deepCopy(current)
		}

		for i := start; i < len(allPaths); i++ {
			path := allPaths[i]
			if isDisjoint(path, used, col) {
				for _, room := range path {
					if !room.IsStart && !room.IsEnd {
						used[room.Name] = true
					}
				}
				current = append(current, path)
				tryCombos(i+1, current, used)
				current = current[:len(current)-1]
				for _, room := range path {
					if !room.IsStart && !room.IsEnd {
						delete(used, room.Name)
					}
				}
			}
		}
	}

	tryCombos(0, [][]*colony.Room{}, make(map[string]bool))
	return bestCombo
}

// Helpers

func contains(path []*colony.Room, room *colony.Room) bool {
	for _, r := range path {
		if r == room {
			return true
		}
	}
	return false
}

func isDisjoint(path []*colony.Room, used map[string]bool, colony *colony.Colony) bool {
	for _, r := range path {
		if r.IsStart || r.IsEnd {
			continue
		}
		if used[r.Name] {
			return false
		}
	}
	return true
}

func totalLength(paths [][]*colony.Room) int {
	sum := 0
	for _, path := range paths {
		sum += len(path)
	}
	return sum
}

func deepCopy(paths [][]*colony.Room) [][]*colony.Room {
	copy := make([][]*colony.Room, len(paths))
	for i, path := range paths {
		tmp := make([]*colony.Room, len(path))
		copy[i] = append(tmp[:0], path...)
	}
	return copy
}
