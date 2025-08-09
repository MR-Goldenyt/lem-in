package main

import (
	"bufio"
	"fmt"
	"os"

	"lem-in/parser"
	"lem-in/pathfinder"
	"lem-in/simulator"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <input_file>")
		return
	}

	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("ERROR: could not open file: %v\n", err)
		return
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("ERROR: reading input: %v\n", err)
		return
	}

	farm, err := parser.ParseInput(lines)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// Print original input (must match spec)
	for _, line := range lines {
		fmt.Println(line)
	}

	// Find and prepare paths
	raw := pathfinder.FindPaths(farm)
	if len(raw) == 0 {
		fmt.Println("ERROR: no valid path found")
		return
	}

	// Convert paths from []*Room to []string with exact room names
	paths := make([][]string, len(raw))
	for i, p := range raw {
		for _, r := range p {
			paths[i] = append(paths[i], r.Name)
		}
	}

	// // Debug print to check paths
	// fmt.Println()
	// for i, p := range paths {
	// 	fmt.Printf("Path %d: %v\n", i+1, p)
	// }

	fmt.Println()

	simulator.Simulate(paths, farm.AntCount)
}
