package solver

import (
	"fmt"
	"sort"
	"strings"

	"lem-in/internal/colony"
	"lem-in/internal/graph"
)

// Solve orchestrates the entire ant pathfinding and movement simulation
func Solve(col *colony.Colony) ([]string, error) {
	// Find optimal paths
	paths := graph.FindOptimalPaths(col)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no path found from start to end")
	}

	// Create output lines starting with the input echo
	var output []string

	// Echo the input
	output = append(output, fmt.Sprintf("%d", col.NumberOfAnts))
	for _, room := range col.RoomsOrder {
		if room.IsStart {
			output = append(output, "##start")
		} else if room.IsEnd {
			output = append(output, "##end")
		}
		output = append(output, fmt.Sprintf("%s %d %d", room.Name, room.X, room.Y))
	}
	for _, link := range col.LinksRaw {
		output = append(output, fmt.Sprintf("%s-%s", link[0], link[1]))
	}
	output = append(output, "") // Empty line before moves

	// Assign ants to paths and simulate movement
	ants := assignAntsToPaths(paths, col.NumberOfAnts)
	moveLines := simulateMovement(ants, col)
	output = append(output, moveLines...)

	return output, nil
}

// assignAntsToPaths distributes ants across available paths optimally
func assignAntsToPaths(paths [][]*colony.Room, numAnts int) []*colony.Ant {
	var ants []*colony.Ant

	for i := 1; i <= numAnts; i++ {
		// Find the best path (shortest total time = path length + ants already on it)
		bestPath := paths[0]
		bestScore := len(bestPath) + countAntsOnPath(ants, bestPath)

		for j := 1; j < len(paths); j++ {
			currentScore := len(paths[j]) + countAntsOnPath(ants, paths[j])
			if currentScore < bestScore {
				bestPath = paths[j]
				bestScore = currentScore
			}
		}

		ant := &colony.Ant{
			ID:   i,
			Path: bestPath,
		}
		ants = append(ants, ant)
	}

	return ants
}

// countAntsOnPath counts how many ants are assigned to a specific path
func countAntsOnPath(ants []*colony.Ant, path []*colony.Room) int {
	count := 0
	for _, ant := range ants {
		if equalPaths(ant.Path, path) {
			count++
		}
	}
	return count
}

// equalPaths checks if two paths are identical
func equalPaths(a, b []*colony.Room) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

// simulateMovement runs the turn-by-turn simulation of ant movement
func simulateMovement(ants []*colony.Ant, col *colony.Colony) []string {
	var moveLines []string
	occupiedRooms := make(map[string]*colony.Ant)
	finished := 0
	totalAnts := len(ants)
	antMoveID := 1

	for finished < totalAnts {
		var turnMoves []string
		usedTunnels := make(map[string]bool)
		occupiedThisTurn := make(map[string]bool)

		// Reset moved flag for all ants
		for _, ant := range ants {
			ant.Moved = false
		}

		// Process each ant's potential move
		for _, ant := range ants {
			if ant.Done || ant.Index >= len(ant.Path)-1 || ant.Moved {
				continue
			}

			src := ant.Path[ant.Index].Name
			dst := ant.Path[ant.Index+1].Name
			tunnelKey := src + "-" + dst

			// Check if move is valid
			if usedTunnels[tunnelKey] ||
				(dst != col.End.Name && occupiedThisTurn[dst]) ||
				(dst != col.End.Name && occupiedRooms[dst] != nil) {
				continue
			}

			// Execute the move
			ant.Index++
			room := ant.Path[ant.Index]

			// Assign move ID on first move
			if ant.MoveID == 0 {
				ant.MoveID = antMoveID
				antMoveID++
			}

			// Record the move
			turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", ant.MoveID, room.Name))
			usedTunnels[tunnelKey] = true
			ant.Moved = true

			// Update room occupancy
			if room.Name != col.End.Name {
				occupiedThisTurn[dst] = true
				occupiedRooms[dst] = ant
			}

			// Check if ant reached the end
			if room.IsEnd {
				ant.Done = true
				finished++
			}

			// Free the source room (unless it's the start)
			if !ant.Path[ant.Index-1].IsStart {
				delete(occupiedRooms, src)
			}
		}

		// Sort moves by ant ID and add to output
		if len(turnMoves) > 0 {
			sort.SliceStable(turnMoves, func(i, j int) bool {
				idI := extractMoveID(turnMoves[i])
				idJ := extractMoveID(turnMoves[j])
				return idI < idJ
			})
			moveLines = append(moveLines, strings.Join(turnMoves, " "))
		}
	}

	return moveLines
}

// extractMoveID extracts the ant ID from a move string like "L3-room"
func extractMoveID(move string) int {
	var id int
	fmt.Sscanf(move, "L%d-", &id)
	return id
}
