package day6

import (
	"strconv"
	"strings"
)

type LightGrid struct {
	Grid map[int64][]int64
}

const (
	CONNECTION_SEPARATOR = ","
	LIGHT_SEPARATOR      = '-'
)

func ParseGrid(lines []string) *LightGrid {
	lightGridMap := make(map[int64][]int64)
	lightGrid := &LightGrid{
		Grid: lightGridMap,
	}

	for _, line := range lines {
		lightGrid.ParseLine(line)
	}

	return lightGrid
}

func (l *LightGrid) ParseLine(line string) {
	lightSeparatorIdx := strings.IndexRune(line, LIGHT_SEPARATOR)
	lightStr := line[:lightSeparatorIdx]
	light, _ := strconv.ParseInt(lightStr, 10, 64)
	connectedLights := strings.Split(line[lightSeparatorIdx+1:], CONNECTION_SEPARATOR)

	for _, connectedLightStr := range connectedLights {
		connectedLight, _ := strconv.ParseInt(connectedLightStr, 10, 64)

		l.Grid[light] = append(l.Grid[light], connectedLight)
		l.Grid[connectedLight] = append(l.Grid[connectedLight], light)
	}
}
