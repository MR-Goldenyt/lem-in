package simulator

import (
	"fmt"
	"sort"
)

type Ant struct {
	id       int
	path     []string
	pos      int  // -1 = waiting at start
	finished bool
}

func Simulate(paths [][]string, antCount int) {
	ants := []*Ant{}
	occupied := make(map[string]bool)
	finishedCount := 0
	antID := 1

	for finishedCount < antCount {
		var moves []string

		// Move existing ants forward
		for _, ant := range ants {
			if ant.finished {
				continue
			}
			next := ant.pos + 1
			if next >= len(ant.path) {
				ant.finished = true
				finishedCount++
				if ant.pos >= 0 && ant.pos < len(ant.path)-1 {
					delete(occupied, ant.path[ant.pos])
				}
				continue
			}
			nextRoom := ant.path[next]
			endRoom := ant.path[len(ant.path)-1]

			if nextRoom != endRoom && occupied[nextRoom] {
				continue // can't move
			}

			if ant.pos >= 0 && ant.pos < len(ant.path)-1 {
				delete(occupied, ant.path[ant.pos])
			}
			ant.pos = next
			if nextRoom != endRoom {
				occupied[nextRoom] = true
			}
			moves = append(moves, fmt.Sprintf("L%d-%s", ant.id, nextRoom))
		}

		// Add new ants at start if possible
		for i := 0; antID <= antCount && i < len(paths); i++ {
			path := paths[i]
			firstStep := path[1]
			if !occupied[firstStep] {
				ant := &Ant{id: antID, path: path, pos: 1}
				ants = append(ants, ant)
				occupied[firstStep] = true
				moves = append(moves, fmt.Sprintf("L%d-%s", antID, firstStep))
				antID++
			}
		}

		// Print moves
		if len(moves) > 0 {
			sort.Slice(moves, func(i, j int) bool { return moves[i] < moves[j] })
			fmt.Println(joinMoves(moves))
		}
	}
}

func joinMoves(moves []string) string {
	return fmt.Sprint(moves[0], func() string {
		if len(moves) == 1 {
			return ""
		}
		return " " + joinMoves(moves[1:])
	}())
}
