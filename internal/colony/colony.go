package colony

type Room struct {
	Name      string
	X, Y      int
	Neighbors []*Room
	IsStart   bool
	IsEnd     bool
}

type Colony struct {
	NumberOfAnts int
	Rooms        map[string]*Room
	RoomsOrder   []*Room
	Start        *Room
	End          *Room
	LinksRaw     [][2]string
	Coords       map[string]bool
}

type Ant struct {
	ID     int
	Path   []*Room
	Index  int
	Done   bool
	Moved  bool
	MoveID int
}

func NewColony() *Colony {
	return &Colony{
		Rooms:      make(map[string]*Room),
		RoomsOrder: make([]*Room, 0),
		LinksRaw:   make([][2]string, 0),
		Coords:     make(map[string]bool),
	}
}

func NewRoom(name string, x, y int, isStart, isEnd bool) *Room {
	return &Room{
		Name:      name,
		X:         x,
		Y:         y,
		Neighbors: make([]*Room, 0),
		IsStart:   isStart,
		IsEnd:     isEnd,
	}
}
