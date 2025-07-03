package colony

type ColonyStruct struct {
	Ants    int
	Rooms   map[string]*RoomStruct
	Start   *RoomStruct
	End     *RoomStruct
	Tunnels map[string][]string
}

type RoomStruct struct {
	Name string
	X, Y int
}

type AntStruct struct {
	ID      int
	Current *RoomStruct
	Target  *RoomStruct
}

var (
	Colony ColonyStruct
)
