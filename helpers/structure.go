package helpers

import "fmt"

// Room represents a room in the colony
type Room struct {
	Name    string  // unique room name
	X, Y    int     // coordinates
	Links   []*Room // adjacent rooms (tunnels)
	IsStart bool    // true if this is the start room
	IsEnd   bool    // true if this is the end room

	// You can add more fields here like ant presence if needed later
}

// Farm represents the entire ant colony graph
type Farm struct {
	AntCount int
	Rooms    map[string]*Room // map room name to Room pointer

	Start *Room
	End   *Room
}

// NewFarm creates a new Farm with an ant count and initialized map
func NewFarm(antCount int) *Farm {
	return &Farm{
		AntCount: antCount,
		Rooms:    make(map[string]*Room),
	}
}

// AddRoom adds a room to the Farm, error if duplicate room name
func (f *Farm) AddRoom(room *Room) error {
	if _, exists := f.Rooms[room.Name]; exists {
		return fmt.Errorf("duplicate room name: %s", room.Name)
	}
	f.Rooms[room.Name] = room
	return nil
}

// AddLink adds a bidirectional link between two rooms by name
func (f *Farm) AddLink(name1, name2 string) error {
	r1, ok1 := f.Rooms[name1]
	r2, ok2 := f.Rooms[name2]
	if !ok1 || !ok2 {
		return fmt.Errorf("link references unknown room(s): %s - %s", name1, name2)
	}
	// Prevent duplicate links
	for _, linked := range r1.Links {
		if linked == r2 {
			return fmt.Errorf("duplicate link between %s and %s", name1, name2)
		}
	}
	r1.Links = append(r1.Links, r2)
	r2.Links = append(r2.Links, r1)
	return nil
}