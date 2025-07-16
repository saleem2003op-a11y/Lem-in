package output

import (
	"fmt"
	"lem-in/internal/colony"
	"os"
	"sort"
	"strings"
)

func PrintOutput(col *colony.Colony, pathsFound [][]*colony.Room) {
	fmt.Println(col.NumberOfAnts)
	for _, room := range col.Rooms {
		if room.IsStart {
			fmt.Println("##start")
		} else if room.IsEnd {
			fmt.Println("##end")
		}
		fmt.Printf("%s %d %d\n", room.Name, room.X, room.Y)
	}
	for _, link := range col.LinksRaw {
		fmt.Printf("%s-%s\n", link[0], link[1])
	}
	fmt.Println()
	sort.Slice(pathsFound, func(i, j int) bool {
		return len(pathsFound[i]) < len(pathsFound[j])
	})

	ants := assignAntsToPaths(pathsFound, col.NumberOfAnts)
	simulate(ants, col)
}

func countAntsOnPath(ants []*colony.Ant, path []*colony.Room) int {
	count := 0
	for _, ant := range ants {
		if equalPath(ant.Path, path) {
			count++
		}
	}
	return count
}

func equalPath(a, b []*colony.Room) bool {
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

func assignAntsToPaths(paths [][]*colony.Room, numAnts int) []*colony.Ant {
	ants := []*colony.Ant{}

	for i := 1; i <= numAnts; i++ {
		best := paths[0]
		bestCount := countAntsOnPath(ants, best)
		for j := 1; j < len(paths); j++ {
			currentCount := countAntsOnPath(ants, paths[j])
			if len(paths[j])+currentCount < len(best)+bestCount {
				best = paths[j]
				bestCount = currentCount
			}
		}
		ants = append(ants, &colony.Ant{ID: i, Path: best})
	}
	return ants
}

func extractMoveID(move string) int {
	var id int
	_, _ = fmt.Sscanf(move, "L%d-", &id)
	return id
}

func simulate(ants []*colony.Ant, col *colony.Colony) {
	occupiedRooms := make(map[string]*colony.Ant)
	finished := 0
	n := len(ants)
	antMoveID := 1
	maxMoveID := len(ants)

	for finished < n {
		output := []string{}
		usedTunnels := make(map[string]bool)
		occupiedThisTurn := make(map[string]bool)

		for _, ant := range ants {
			ant.Moved = false
		}

		for _, ant := range ants {
			if ant.Done || ant.Index >= len(ant.Path)-1 || ant.Moved {
				continue
			}
			src := ant.Path[ant.Index].Name
			dst := ant.Path[ant.Index+1].Name
			tunnelKey := src + "-" + dst
			if usedTunnels[tunnelKey] ||
				(dst != col.End.Name && occupiedThisTurn[dst]) ||
				(dst != col.End.Name && occupiedRooms[dst] != nil) {
				continue
			}
			ant.Index++
			room := ant.Path[ant.Index]
			if ant.MoveID == 0 {
				ant.MoveID = antMoveID
				antMoveID++
				if antMoveID > maxMoveID+1 {
					fmt.Fprintln(os.Stderr, "ERROR: move numbering exceeded total ants")
					os.Exit(1)
				}
			}
			output = append(output, fmt.Sprintf("L%d-%s", ant.MoveID, room.Name))
			usedTunnels[tunnelKey] = true
			if room.Name != col.End.Name {
				occupiedThisTurn[dst] = true
				occupiedRooms[dst] = ant
			}
			ant.Moved = true
			if room.IsEnd {
				ant.Done = true
				finished++
			}
			if !ant.Path[ant.Index-1].IsStart {
				delete(occupiedRooms, src)
			}
		}

		if len(output) > 0 {
			sort.SliceStable(output, func(i, j int) bool {
				idI := extractMoveID(output[i])
				idJ := extractMoveID(output[j])
				return idI < idJ
			})
			fmt.Println(strings.Join(output, " "))
		}
	}
}
