package helpers

import (
	"strconv"
	"strings"
)

// Validates room name doesn't start with L or #
func IsValidRoomName(name string) bool {
	return !strings.HasPrefix(name, "L") && !strings.HasPrefix(name, "#")
}

// Parses coordinates safely
func ParseCoordinates(xStr, yStr string) (int, int, error) {
	x, err := strconv.Atoi(xStr)
	if err != nil {
		return 0, 0, err
	}
	y, err := strconv.Atoi(yStr)
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}
