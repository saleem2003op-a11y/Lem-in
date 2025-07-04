package colony

type ColonyStruct struct {
	Ants  int
	Rooms map[string]*RoomStruct
	Start *RoomStruct
	End   *RoomStruct
}

type RoomStruct struct {
	Name      string
	X, Y      int
	Neighbors []*RoomStruct
}

type AntStruct struct {
	ID      int
	Current *RoomStruct
	Target  *RoomStruct
}

// arr = [[2,3,6],[4],[6],[]]

//
//finding

// validate moove
//

//parsing
//define pathes
//1234
