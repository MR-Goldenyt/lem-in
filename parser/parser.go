package parser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"lem-in/helpers"
)

func ParseInput(lines []string) (*helpers.Farm, error) {
	if len(lines) == 0 {
		return nil, errors.New("empty input")
	}

	antCount, err := parseAntCount(lines[0])
	if err != nil {
		return nil, err
	}
	farm := helpers.NewFarm(antCount)

	var (
		isStartNext bool
		isEndNext   bool
		roomsParsed = false
	)

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##") {
			continue
		}

		switch line {
		case "##start":
			isStartNext = true
			continue
		case "##end":
			isEndNext = true
			continue
		}

		if isRoomLine(line) && !roomsParsed {
			room, err := parseRoom(line, isStartNext, isEndNext)
			if err != nil {
				return nil, err
			}
			if err := farm.AddRoom(room); err != nil {
				return nil, err
			}
			if room.IsStart {
				if farm.Start != nil {
					return nil, errors.New("multiple start rooms")
				}
				farm.Start = room
			}
			if room.IsEnd {
				if farm.End != nil {
					return nil, errors.New("multiple end rooms")
				}
				farm.End = room
			}
			isStartNext, isEndNext = false, false
		} else if isLinkLine(line) {
			roomsParsed = true
			if err := parseLink(line, farm); err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf("invalid line: %s", line)
		}
	}

	if farm.Start == nil || farm.End == nil {
		return nil, errors.New("missing start or end room")
	}

	return farm, nil
}

func parseAntCount(line string) (int, error) {
	antCount, err := strconv.Atoi(line)
	if err != nil || antCount <= 0 {
		return 0, errors.New("invalid number of ants")
	}
	return antCount, nil
}

func parseRoom(line string, isStart, isEnd bool) (*helpers.Room, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return nil, errors.New("invalid room format")
	}

	name := fields[0]
	if !helpers.IsValidRoomName(name) {
		return nil, fmt.Errorf("invalid room name: %s", name)
	}

	x, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, errors.New("invalid room X coordinate")
	}
	y, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, errors.New("invalid room Y coordinate")
	}

	room := &helpers.Room{
		Name:    name,
		X:       x,
		Y:       y,
		IsStart: isStart,
		IsEnd:   isEnd,
	}

	return room, nil
}

func parseLink(line string, farm *helpers.Farm) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return errors.New("invalid link format")
	}
	name1 := parts[0]
	name2 := parts[1]

	return farm.AddLink(name1, name2)
}

func isRoomLine(line string) bool {
	if strings.HasPrefix(line, "L") || strings.HasPrefix(line, "#") {
		return false
	}
	parts := strings.Fields(line)
	return len(parts) == 3
}

func isLinkLine(line string) bool {
	return strings.Count(line, "-") == 1 && !strings.Contains(line, " ")
}
