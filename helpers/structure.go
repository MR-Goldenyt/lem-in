package helpers

// Edge represents an edge in the flow graph
type Edge struct {
	To   int
	Rev  int
	Cap  int
	Flow int
}

// FlowGraph represents the flow graph
type FlowGraph struct {
	G [][]Edge
}

// Path represents a path of rooms
type Path struct {
	Rooms []string
	Len   int
}

// Route represents a path + assigned ants + ant positions on it
type Route struct {
	Path  Path
	Ants  int
	Steps []int // positions of ants on path (index in Rooms), 0 = before start
}
