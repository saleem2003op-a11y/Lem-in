package solver



import (

	"lem-in/internal/colony"

)



func BFS(start, end *colony.RoomStruct) []*colony.RoomStruct {

	// Each element in the queue is a full path so far

	queue := [][]*colony.RoomStruct{{start}}



	// Visited to avoid cycles

	visited := map[string]bool{start.Name: true}



	for len(queue) > 0 {

		// Pop first path

		path := queue[0]

		queue = queue[1:]



		// Get last room in path

		last := path[len(path)-1]



		// If we reached the end, return this path

		if last == end {

			return path

		}



		// Expand neighbors

		for _, neighbor := range last.Neighbors {

			if !visited[neighbor.Name] {

				visited[neighbor.Name] = true



				// Copy the current path

				newPath := append([]*colony.RoomStruct{}, path...)

				newPath = append(newPath, neighbor)



				// Add new path to queue

				queue = append(queue, newPath)

			}

		}

	}



	// No path found

	return nil

}