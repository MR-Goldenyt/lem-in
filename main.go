package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"lem-in/parser"
	"lem-in/pathfinder"
)

const MaxAntsHard = 2_000_000

func main() {
	start := time.Now()
	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid data format, missing file argument")
		return
	}
	path := os.Args[1]

	f, err := os.Open(path)
	if err != nil {
		fmt.Println("ERROR: invalid data format, cannot open file")
		return
	}
	defer f.Close()

	lines, err := readAllLines(f)
	if err != nil {
		fmt.Println("ERROR: invalid data format, read failure")
		return
	}

	im, perr := parser.ParseMap(lines)
	if perr != nil {
		fmt.Println(perr.Error())
		return
	}

	if im.Ants < 1 {
		fmt.Println("ERROR: invalid data format, invalid number of ants")
		return
	}
	if im.Ants > MaxAntsHard {
		fmt.Printf("ERROR: invalid data format, too many ants (>%d)\n", MaxAntsHard)
		return
	}

	// Echo original input exactly
	for _, ln := range lines {
		fmt.Println(ln)
	}
	fmt.Println()

	moves, serr := pathfinder.Solve(im)
	if serr != nil {
		fmt.Println(serr.Error())
		return
	}

	if len(moves) == 0 {
		return
	}

	for _, tokens := range moves {
		if len(tokens) == 0 {
			continue
		}
		fmt.Println(strings.Join(tokens, " "))
	}
	elapsed := time.Since(start).Seconds()
	fmt.Printf("Execution took %.3fs\n", elapsed)
}

func readAllLines(f *os.File) ([]string, error) {
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	sc.Buffer(buf, 1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}
