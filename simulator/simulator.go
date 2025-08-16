package simulator

import (
	"fmt"
	"lem-in/helpers"
)

// assignAntsToPaths distributes ants to paths minimizing total steps
func assignAntsToPaths(ants int, paths []helpers.Path) []helpers.Route {
	routes := make([]helpers.Route, len(paths))
	antsLeft := ants
	for i := range paths {
		routes[i] = helpers.Route{Path: paths[i], Ants: 0}
	}

	for antsLeft > 0 {
		bestIdx := -1
		bestTime := 1 << 30
		for i, r := range routes {
			time := r.Path.Len + r.Ants
			if time < bestTime {
				bestTime = time
				bestIdx = i
			}
		}
		routes[bestIdx].Ants++
		antsLeft--
	}

	return routes
}

func Simulate(ants int, paths []helpers.Path) [][]string {
	routes := assignAntsToPaths(ants, paths)

	type ant struct {
		id    int
		route int
		pos   int
	}

	activeAnts := []ant{}
	antsFinished := 0
	nextAntID := 1
	var rounds [][]string

	for antsFinished < ants {
		newActiveAnts := []ant{}
		movesThisRound := []string{}

		// Move ants forward
		for _, a := range activeAnts {
			a.pos++
			if a.pos == routes[a.route].Path.Len {
				antsFinished++
			} else {
				movesThisRound = append(movesThisRound, fmt.Sprintf("L%d-%s", a.id, routes[a.route].Path.Rooms[a.pos]))
				newActiveAnts = append(newActiveAnts, a)
			}
		}
		activeAnts = newActiveAnts

		// Add new ants if possible
		for i := range routes {
			route := &routes[i]
			startOccupied := false
			for _, a := range activeAnts {
				if a.route == i && a.pos == 1 {
					startOccupied = true
					break
				}
			}
			if route.Ants > 0 && !startOccupied && nextAntID <= ants {
				movesThisRound = append(movesThisRound, fmt.Sprintf("L%d-%s", nextAntID, route.Path.Rooms[1]))
				activeAnts = append(activeAnts, ant{id: nextAntID, route: i, pos: 1})
				route.Ants--
				nextAntID++
			}
		}

		if len(movesThisRound) > 0 {
			rounds = append(rounds, movesThisRound)
		}
	}

	return rounds
}
