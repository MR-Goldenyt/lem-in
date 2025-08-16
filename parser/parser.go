package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// Room type for room info
type Room struct {
	Name string
	X, Y int
}

// InputMap contains parsed input data
type InputMap struct {
	Ants  int
	Start string
	End   string
	Rooms map[string]Room
	Adj   map[string]map[string]bool // adjacency (undirected)
}

// ParseMap parses lines of input into InputMap structure
func ParseMap(lines []string) (*InputMap, error) {
	if len(lines) == 0 {
		return nil, fmt.Errorf("ERROR: invalid data format, empty file")
	}

	antsLine := strings.TrimSpace(lines[0])
	ants, err := strconv.Atoi(antsLine)
	if err != nil || ants <= 0 {
		return nil, fmt.Errorf("ERROR: invalid data format, invalid number of Ants")
	}

	im := &InputMap{
		Ants:  ants,
		Rooms: make(map[string]Room),
		Adj:   make(map[string]map[string]bool),
	}

	var expectStart, expectEnd bool
	var seenStart, seenEnd bool

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "##") {
				switch line {
				case "##start":
					if seenStart || expectStart || expectEnd {
						return nil, fmt.Errorf("ERROR: invalid data format, duplicate or misplaced start")
					}
					expectStart = true
				case "##end":
					if seenEnd || expectEnd || expectStart {
						return nil, fmt.Errorf("ERROR: invalid data format, duplicate or misplaced end")
					}
					expectEnd = true
				default:
					// unknown commands ignored
				}
			}
			continue
		}

		fields := strings.Fields(line)
		isRoom := false
		if len(fields) == 3 {
			if x, err1 := strconv.Atoi(fields[1]); err1 == nil {
				if y, err2 := strconv.Atoi(fields[2]); err2 == nil {
					name := fields[0]
					if !validRoomName(name) {
						return nil, fmt.Errorf("ERROR: invalid data format, invalid room name")
					}
					if _, ok := im.Rooms[name]; ok {
						return nil, fmt.Errorf("ERROR: invalid data format, duplicated room")
					}
					im.Rooms[name] = Room{Name: name, X: x, Y: y}
					if im.Adj[name] == nil {
						im.Adj[name] = make(map[string]bool)
					}
					if expectStart {
						im.Start = name
						expectStart = false
						seenStart = true
					}
					if expectEnd {
						im.End = name
						expectEnd = false
						seenEnd = true
					}
					isRoom = true
				}
			}
		}
		if isRoom {
			continue
		}

		if strings.IndexByte(line, ' ') == -1 && strings.Contains(line, "-") {
			parts := strings.Split(line, "-")
			if len(parts) != 2 {
				return nil, fmt.Errorf("ERROR: invalid data format, bad link syntax")
			}
			a, b := parts[0], parts[1]
			if a == "" || b == "" || a == b {
				return nil, fmt.Errorf("ERROR: invalid data format, invalid link")
			}
			if im.Rooms[a].Name == "" || im.Rooms[b].Name == "" {
				return nil, fmt.Errorf("ERROR: invalid data format, link to unknown room")
			}
			if im.Adj[a] == nil {
				im.Adj[a] = make(map[string]bool)
			}
			if im.Adj[b] == nil {
				im.Adj[b] = make(map[string]bool)
			}
			if im.Adj[a][b] || im.Adj[b][a] {
				return nil, fmt.Errorf("ERROR: invalid data format, duplicate link")
			}
			im.Adj[a][b] = true
			im.Adj[b][a] = true
			continue
		}

		return nil, fmt.Errorf("ERROR: invalid data format, unknown line")
	}

	if expectStart || expectEnd {
		return nil, fmt.Errorf("ERROR: invalid data format, start/end without room definition")
	}
	if !seenStart {
		return nil, fmt.Errorf("ERROR: invalid data format, no start room found")
	}
	if !seenEnd {
		return nil, fmt.Errorf("ERROR: invalid data format, no end room found")
	}
	return im, nil
}

func validRoomName(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == 'L' || s[0] == '#' {
		return false
	}
	return !strings.ContainsAny(s, " \t\r\n")
}
