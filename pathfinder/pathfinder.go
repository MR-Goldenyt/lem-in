package pathfinder

import (
	"sort"

	"lem-in/helpers"
)

// Public: Find all shortest non-overlapping paths using BFS
func FindPaths(farm *helpers.Farm) [][]*helpers.Room {
	allPaths := bfs(farm)
	return filterCompatiblePaths(allPaths)
}

// Public: Choose the best set of paths based on number of ants and path lengths
func SelectOptimalPaths(allPaths [][]*helpers.Room, antCount int) [][]*helpers.Room {
	// Simple greedy approach: use as many compatible paths as possible
	return filterCompatiblePaths(allPaths)
}

// Performs BFS to find multiple shortest paths from start to end
func bfs(farm *helpers.Farm) [][]*helpers.Room {
	var paths [][]*helpers.Room

	queue := [][]*helpers.Room{{farm.Start}}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		last := path[len(path)-1]

		if last == farm.End {
			paths = append(paths, clonePath(path))
			continue
		}

		for _, neighbor := range last.Links {
			if contains(path, neighbor) || neighbor == farm.Start {
				continue
			}
			newPath := append(clonePath(path), neighbor)
			queue = append(queue, newPath)
		}
	}

	return paths
}

// Clones a path to avoid mutation
func clonePath(path []*helpers.Room) []*helpers.Room {
	newPath := make([]*helpers.Room, len(path))
	copy(newPath, path)
	return newPath
}

// Checks if a path contains a given room
func contains(path []*helpers.Room, room *helpers.Room) bool {
	for _, r := range path {
		if r == room {
			return true
		}
	}
	return false
}

// Returns true if two paths share a room (excluding start/end)
func hasConflict(p1, p2 []*helpers.Room) bool {
	seen := make(map[string]bool)
	for i := 1; i < len(p1)-1; i++ {
		seen[p1[i].Name] = true
	}
	for i := 1; i < len(p2)-1; i++ {
		if seen[p2[i].Name] {
			return true
		}
	}
	return false
}

// Filters out paths that conflict with each other
func filterCompatiblePaths(allPaths [][]*helpers.Room) [][]*helpers.Room {
	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	var result [][]*helpers.Room
	occupied := make(map[string]bool)

	for _, path := range allPaths {
		conflict := false
		for _, room := range path[1 : len(path)-1] {
			if occupied[room.Name] {
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		for _, room := range path[1 : len(path)-1] {
			occupied[room.Name] = true
		}
		result = append(result, path)
	}
	return result
}