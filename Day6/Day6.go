package day6

import (
	definition "aocMain/aocCommon/go/definitions"
	reader "aocMain/aocCommon/go/readers"
	"fmt"
	"math"
	"slices"
)

type Day6 struct {
	reader *reader.Reader
}

var (
	lightsToCacheCoordinates = []int64{1, 2, 3, 2026}
	light1Coordinates        = definition.NewPair(47, 30)
	light2Coordinates        = definition.NewPair(29, 59)
	light3Coordinates        = definition.NewPair(56, 35)
)

func NewDay6(inputFileName string) *Day6 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}
	return &Day6{
		reader: reader,
	}
}

func (d *Day6) RunPart1() {
	lightGrid := ParseGrid(d.reader.GetAllLines()).Grid

	for len(lightGrid) > 1 {
		var outerSquareLights []int64

		// find all lights in the outer square first
		for light, connections := range lightGrid {
			// this means you're in the outermost square right now
			if len(connections) == 2 || len(connections) == 3 {
				outerSquareLights = append(outerSquareLights, light)
			}
		}

		fmt.Printf("\nOutsquare lights %d\n\n", outerSquareLights)

		for _, outerSquareLight := range outerSquareLights {
			connections := lightGrid[outerSquareLight]

			// corner lights (with 2 connections) can be directly deleted
			if len(connections) > 2 {
				for _, connection := range connections {
					if slices.Contains(outerSquareLights, connection) {
						// don't need to deal with removing outer square lights
						continue
					}
					connectionList := lightGrid[connection]
					idx := slices.IndexFunc(connectionList, func(val int64) bool { return val == outerSquareLight })
					lightGrid[connection] = append(connectionList[:idx], connectionList[idx+1:]...)
				}
			}

			delete(lightGrid, outerSquareLight)
		}
	}

	for k, _ := range lightGrid {
		fmt.Printf("Result for part 1 is %d\n", k)
		break
	}

}

func (d *Day6) RunPart2() {
	lightGrid := ParseGrid(d.reader.GetAllLines()).Grid

	// now we're... building a grid!
	numLights := len(lightGrid)
	numRows := int(math.Sqrt(float64(numLights)))
	fmt.Printf("Square size %d\n", numRows)

	var actualGrid [][]int64

	cachedCoordinates := make(map[int64]*definition.Pair)

	for r := 0; r < numRows; r++ {
		var internalGrid []int64
		for c := 0; c < numRows; c++ {
			internalGrid = append(internalGrid, 0)
		}
		actualGrid = append(actualGrid, internalGrid)
	}

	outerRowLights := make(map[int64]int)
	var outerCornerLights []int64
	outerSquareLights := make(map[int64]int)

	// run this once to get the outer square done
	for light, connections := range lightGrid {
		// this means you're in the outermost square right now
		if len(connections) == 2 {
			outerCornerLights = append(outerCornerLights, light)
			outerSquareLights[light] = 1
		} else if len(connections) == 3 {
			outerRowLights[light] = 1
			outerSquareLights[light] = 1
		}
	}

	cachedLights := make(map[int64]int)
	// just start with the first one
	outerRowLight := outerCornerLights[0]
	cornerIdx := 0
	for len(outerCornerLights) > 0 {
		rowPtr := 0
		colPtr := 0
		switch cornerIdx {
		case 0:
			rowPtr = 0
			colPtr = 0
		case 1:
			rowPtr = 0
			colPtr = numRows - 1
		case 2:
			rowPtr = numRows - 1
			colPtr = numRows - 1
		case 3:
			rowPtr = numRows - 1
			colPtr = 0
		}

		if slices.Contains(lightsToCacheCoordinates, outerRowLight) {
			cachedCoordinates[outerRowLight] = definition.NewPair(int64(rowPtr), int64(colPtr))
		}
		actualGrid[rowPtr][colPtr] = outerRowLight
		cachedLights[outerRowLight] = 1

		idx := slices.IndexFunc(outerCornerLights, func(val int64) bool { return val == int64(outerRowLight) })
		outerCornerLights = append(outerCornerLights[:idx], outerCornerLights[idx+1:]...)

		connectingLight := int64(0)
		for _, connection := range lightGrid[outerRowLight] {
			if _, ok := cachedLights[connection]; !ok {
				connectingLight = connection
				break
			}
		}
		for !slices.Contains(outerCornerLights, connectingLight) {
			switch cornerIdx {
			case 0:
				colPtr++
			case 1:
				rowPtr++
			case 2:
				colPtr--
			case 3:
				rowPtr--
			}
			cachedLights[connectingLight] = 1
			if slices.Contains(lightsToCacheCoordinates, connectingLight) {
				cachedCoordinates[connectingLight] = definition.NewPair(int64(rowPtr), int64(colPtr))
			}
			actualGrid[rowPtr][colPtr] = connectingLight
			connectingGrid := lightGrid[connectingLight]
			found := false
			for _, connect := range connectingGrid {
				if _, ok := cachedLights[connect]; !ok {
					if _, ok := outerSquareLights[connect]; ok {
						connectingLight = connect
						found = true
						break
					}
				}
			}

			if !found {
				break
			}
		}
		outerRowLight = connectingLight

		cornerIdx++
	}

	//fmt.Printf("Grid: %d\n", actualGrid)

	// let's just do rows and move down
	for r := 0; r < numRows-1; r++ {
		for c := 1; c < numRows-1; c++ {
			// read the current rows connections to make the next row
			builtRow := r + 1

			for _, connection := range lightGrid[actualGrid[r][c]] {
				if _, ok := cachedLights[connection]; !ok {
					if slices.Contains(lightsToCacheCoordinates, connection) {
						cachedCoordinates[connection] = definition.NewPair(int64(builtRow), int64(c))
					}
					actualGrid[builtRow][c] = connection
					cachedLights[connection] = 1
				}
			}
		}
	}

	idx := 0
	notFound := true
	for notFound && idx < 8 {
		switch idx {
		case 0:
			// default case as is
			if cachedCoordinates[1].GetX()-cachedCoordinates[2].GetX() == light1Coordinates.GetX()-light2Coordinates.GetX() && cachedCoordinates[1].GetY()-cachedCoordinates[2].GetY() == light1Coordinates.GetY()-light2Coordinates.GetY() {
				notFound = false
			}
		case 1:
			// flip x only
			if cachedCoordinates[1].GetX()*-1-cachedCoordinates[2].GetX()*-1 == light1Coordinates.GetX()-light2Coordinates.GetX() && cachedCoordinates[1].GetY()-cachedCoordinates[2].GetY() == light1Coordinates.GetY()-light2Coordinates.GetY() {
				notFound = false
			}
		case 2:
			// flip y only
			if cachedCoordinates[1].GetX()-cachedCoordinates[2].GetX() == light1Coordinates.GetX()-light2Coordinates.GetX() && cachedCoordinates[1].GetY()*-1-cachedCoordinates[2].GetY()*-1 == light1Coordinates.GetY()-light2Coordinates.GetY() {
				notFound = false
			}
		case 3:
			// flip both x and y
			if cachedCoordinates[1].GetX()*-1-cachedCoordinates[2].GetX()*-1 == light1Coordinates.GetX()-light2Coordinates.GetX() && cachedCoordinates[1].GetY()*-1-cachedCoordinates[2].GetY()*-1 == light1Coordinates.GetY()-light2Coordinates.GetY() {
				notFound = false
			}
		case 4:
			// rotate, but don't flip
			if cachedCoordinates[1].GetX()-cachedCoordinates[2].GetX() == light1Coordinates.GetY()-light2Coordinates.GetY() && cachedCoordinates[1].GetY()-cachedCoordinates[2].GetY() == light1Coordinates.GetX()-light2Coordinates.GetX() {
				notFound = false
			}
		case 5:
			// rotate, then flip x
			if cachedCoordinates[1].GetX()*-1-cachedCoordinates[2].GetX()*-1 == light1Coordinates.GetY()-light2Coordinates.GetY() && cachedCoordinates[1].GetY()-cachedCoordinates[2].GetY() == light1Coordinates.GetX()-light2Coordinates.GetX() {
				notFound = false
			}
		case 6:
			// rotate, then flip y
			if cachedCoordinates[1].GetX()-cachedCoordinates[2].GetX() == light1Coordinates.GetY()-light2Coordinates.GetY() && cachedCoordinates[1].GetY()*-1-cachedCoordinates[2].GetY()*-1 == light1Coordinates.GetX()-light2Coordinates.GetX() {
				notFound = false
			}
		case 7:
			// rotate, then flip both x and y
			// rotate, then flip x
			if cachedCoordinates[1].GetX()*-1-cachedCoordinates[2].GetX()*-1 == light1Coordinates.GetY()-light2Coordinates.GetY() && cachedCoordinates[1].GetY()*-1-cachedCoordinates[2].GetY()*-1 == light1Coordinates.GetX()-light2Coordinates.GetX() {
				notFound = false
			}
		default:
			break
		}

		if notFound {
			idx++
		}
	}

	fmt.Printf("Final idx: %d\n", idx)

	var actualCartesianDistance *definition.Pair
	switch idx {
	case 0:
		// default case as is
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetX()-cachedCoordinates[1].GetX(), cachedCoordinates[2026].GetY()-cachedCoordinates[1].GetY())
	case 1:
		// flip x only
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetX()*-1-cachedCoordinates[1].GetX()*-1, cachedCoordinates[2026].GetY()-cachedCoordinates[1].GetY())
	case 2:
		// flip y only
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetX()-cachedCoordinates[1].GetX(), cachedCoordinates[2026].GetY()*-1-cachedCoordinates[1].GetY()*-1)
	case 3:
		// flip both x and y
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetX()*-1-cachedCoordinates[1].GetX()*-1, cachedCoordinates[2026].GetY()*-1-cachedCoordinates[1].GetY()*-1)
	case 4:
		// rotate, but don't flip
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetY()-cachedCoordinates[1].GetY(), cachedCoordinates[2026].GetX()-cachedCoordinates[1].GetX())
	case 5:
		// rotate, then flip x
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetY()-cachedCoordinates[1].GetY(), cachedCoordinates[2026].GetX()*-1-cachedCoordinates[1].GetX()*-1)
	case 6:
		// rotate, then flip y
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetY()*-1-cachedCoordinates[1].GetY()*-1, cachedCoordinates[2026].GetX()-cachedCoordinates[1].GetX())
	case 7:
		// rotate, then flip both
		actualCartesianDistance = definition.NewPair(cachedCoordinates[2026].GetY()*-1-cachedCoordinates[1].GetY()*-1, cachedCoordinates[2026].GetX()*-1-cachedCoordinates[1].GetX()*-1)
	}

	fmt.Printf("Actual cartesian distance %d,%d\n", actualCartesianDistance.GetX(), actualCartesianDistance.GetY())

	finalCoordinates := definition.NewPair(light1Coordinates.GetX()+actualCartesianDistance.GetX(), light1Coordinates.GetY()+actualCartesianDistance.GetY())
	fmt.Printf("2026 actual coordinates %d,%d\n", finalCoordinates.GetX(), finalCoordinates.GetY())
}
