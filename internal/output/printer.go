package output

import (
	"fmt"
	"lem-in/internal/colony"
)

func PrintOutput(col *colony.Colony) {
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
}
