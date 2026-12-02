package day2

import (
	reader "aocMain/aocCommon/go/readers"
	"fmt"
)

type Day2 struct {
	reader          *reader.Reader
	waypointPattern string
}

const (
	RED_WAYPOINT    = 'r'
	ORANGE_WAYPOINT = 'o'
	YELLOW_WAYPOINT = 'y'
	GREEN_WAYPOINT  = 'g'
	BLUE_WAYPOINT   = 'b'
	VIOLET_WAYPOINT = 'v'

	// enum definition
	RED_WAYPOINT_POS    = 0
	ORANGE_WAYPOINT_POS = 1
	YELLOW_WAYPOINT_POS = 2
	GREEN_WAYPOINT_POS  = 3
	BLUE_WAYPOINT_POS   = 4
	VIOLET_WAYPOINT_POS = 5

	NUM_TYPE_WAYPOINTS = 6
)

var (
	waypointMap = map[rune]int{
		RED_WAYPOINT:    RED_WAYPOINT_POS,
		ORANGE_WAYPOINT: ORANGE_WAYPOINT_POS,
		YELLOW_WAYPOINT: YELLOW_WAYPOINT_POS,
		GREEN_WAYPOINT:  GREEN_WAYPOINT_POS,
		BLUE_WAYPOINT:   BLUE_WAYPOINT_POS,
		VIOLET_WAYPOINT: VIOLET_WAYPOINT_POS,
	}
)

func NewDay2(inputFileName string) *Day2 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}

	waypointPattern := reader.GetAllLines()[0]
	return &Day2{
		reader:          reader,
		waypointPattern: waypointPattern,
	}
}

func (d *Day2) RunPart1() {
	currIdx := 0
	for _, c := range d.waypointPattern {
		currPos := currIdx % NUM_TYPE_WAYPOINTS
		nextPos := waypointMap[c]

		if nextPos > currPos {
			currIdx += nextPos - currPos
		} else {
			distToTravelToEndOfCurrWaypoints := NUM_TYPE_WAYPOINTS - (currIdx % NUM_TYPE_WAYPOINTS)
			distToTravelToNextEndPoint := waypointMap[c]
			currIdx += distToTravelToEndOfCurrWaypoints + distToTravelToNextEndPoint
		}
	}

	fmt.Printf("Result for day 1 is %d\n", currIdx)
}

func (d *Day2) RunPart2() {
	currIdx := 0
	currDist := int64(0)

	waypointCountMap := make(map[rune]int64)

	for _, c := range d.waypointPattern {
		waypointCountMap[c]++
	}

	// start with red
	redDist := calculateChangeInDist(currIdx, RED_WAYPOINT_POS, waypointCountMap[RED_WAYPOINT])
	if redDist > 0 {
		currIdx = RED_WAYPOINT_POS
	}
	currDist += redDist

	// then violet
	violetDist := calculateChangeInDist(currIdx, VIOLET_WAYPOINT_POS, waypointCountMap[VIOLET_WAYPOINT])
	if violetDist > 0 {
		currIdx = VIOLET_WAYPOINT_POS
	}
	currDist += violetDist

	// then blue
	blueDist := calculateChangeInDist(currIdx, BLUE_WAYPOINT_POS, waypointCountMap[BLUE_WAYPOINT])
	if blueDist > 0 {
		currIdx = BLUE_WAYPOINT_POS
	}
	currDist += blueDist

	// then green
	greenDist := calculateChangeInDist(currIdx, GREEN_WAYPOINT_POS, waypointCountMap[GREEN_WAYPOINT])
	if greenDist > 0 {
		currIdx = GREEN_WAYPOINT_POS
	}
	currDist += greenDist

	// then yellow
	yellowDist := calculateChangeInDist(currIdx, YELLOW_WAYPOINT_POS, waypointCountMap[YELLOW_WAYPOINT])
	if yellowDist > 0 {
		currIdx = YELLOW_WAYPOINT_POS
	}
	currDist += yellowDist

	// then orange
	orangeDist := calculateChangeInDist(currIdx, ORANGE_WAYPOINT_POS, waypointCountMap[ORANGE_WAYPOINT])
	if orangeDist > 0 {
		currIdx = ORANGE_WAYPOINT_POS
	}
	currDist += orangeDist

	fmt.Printf("Result for day 2 is %d\n", currDist)
}

func calculateChangeInDist(currIdx, waypointPos int, runeCount int64) int64 {
	initialDistToMove := int64(0)
	totalDist := int64(0)
	// the next highest count would be v,
	if waypointPos > currIdx {
		initialDistToMove = int64(waypointPos - currIdx)
	} else {
		initialDistToMove = int64(NUM_TYPE_WAYPOINTS - currIdx + waypointPos)
	}
	if runeCount > 0 {
		totalDist += initialDistToMove
		runeCount--
	}
	if runeCount > 0 {
		totalDist += runeCount * 6
	}

	return totalDist
}
