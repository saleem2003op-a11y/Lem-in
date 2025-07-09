package solver

import (
	"lem-in/internal/colony"
)

func BFS(start, end *colony.RoomStruct) [][]*colony.RoomStruct {
	// Each element in the queue is a full path so far
	queue := [][]*colony.RoomStruct{{start}}

	// Store all found paths
	var allPaths [][]*colony.RoomStruct

	for len(queue) > 0 {
		// Pop first path
		path := queue[0]
		queue = queue[1:]

		// Get last room in path
		last := path[len(path)-1]

		// If we reached the end, save this path
		if last == end {
			// Make a copy of the path to avoid reference issues
			pathCopy := make([]*colony.RoomStruct, len(path))
			copy(pathCopy, path)
			allPaths = append(allPaths, pathCopy)
			continue // Continue to find more paths
		}

		// Expand neighbors
		for _, neighbor := range last.Neighbors {
			// Check if neighbor is already in current path (avoid cycles)
			inCurrentPath := false
			for _, room := range path {
				if room.Name == neighbor.Name {
					inCurrentPath = true
					break
				}
			}

			if !inCurrentPath {
				// Copy the current path
				newPath := make([]*colony.RoomStruct, len(path))
				copy(newPath, path)
				newPath = append(newPath, neighbor)

				// Add new path to queue
				queue = append(queue, newPath)
			}
		}
	}

	// Filter to keep only node-disjoint paths (sharing only start and end)
	return filterNodeDisjointPaths(allPaths, start, end)
}

// filterNodeDisjointPaths keeps only paths that don't share intermediate nodes
func filterNodeDisjointPaths(paths [][]*colony.RoomStruct, start, end *colony.RoomStruct) [][]*colony.RoomStruct {
	if len(paths) == 0 {
		return paths
	}

	var result [][]*colony.RoomStruct

	// Try each path and see if it conflicts with already selected paths
	for _, candidate := range paths {
		canAdd := true

		// Check if this path conflicts with any already selected path
		for _, selectedPath := range result {
			if pathsShareIntermediateNodes(candidate, selectedPath, start, end) {
				canAdd = false
				break
			}
		}

		if canAdd {
			result = append(result, candidate)
		}
	}

	return result
}

// pathsShareIntermediateNodes checks if two paths share any intermediate nodes
// (ignoring start and end nodes)
func pathsShareIntermediateNodes(path1, path2 []*colony.RoomStruct, start, end *colony.RoomStruct) bool {
	// Get intermediate nodes for path1 (excluding start and end)
	intermediates1 := make(map[string]bool)
	for i := 1; i < len(path1)-1; i++ {
		if path1[i] != start && path1[i] != end {
			intermediates1[path1[i].Name] = true
		}
	}

	// Check if path2 has any of these intermediate nodes
	for i := 1; i < len(path2)-1; i++ {
		if path2[i] != start && path2[i] != end {
			if intermediates1[path2[i].Name] {
				return true
			}
		}
	}

	return false
}
