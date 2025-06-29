package colony

type Colony struct {
	Ants    int
	Rooms   map[string]*Room
	Start   *Room
	End     *Room
	Tunnels map[string][]string
}

type Room struct {
	Name string
	X, Y int
}

type Ant struct {
	ID      int
	Current *Room
	Target  *Room
}
