package day3

import (
	reader "aocMain/aocCommon/go/readers"
	"fmt"
)

type Day3 struct {
	reader   *reader.Reader
	grid     []string
	gridRows int
	gridCols int
}

const (
	TREE   = '#'
	GROUND = '.'
)

func NewDay3(inputFileName string) *Day3 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}
	grid := reader.GetAllLines()
	return &Day3{
		reader:   reader,
		grid:     grid,
		gridRows: len(grid),
		gridCols: len(grid[0]),
	}
}

func (d *Day3) RunPart1() {
	squareCount := int64(0)
	for squareSize := 1; squareSize < d.gridCols; squareSize++ {
		upPointer := 0
		downPointer := upPointer + squareSize
		for downPointer < d.gridRows {
			leftPointer := 0
			rightPointer := leftPointer + squareSize
			for rightPointer < d.gridCols {
				if d.checkIfSquare(leftPointer, rightPointer, upPointer, downPointer) {
					squareCount++
				}
				leftPointer++
				rightPointer++
			}
			upPointer++
			downPointer++
		}
	}

	fmt.Printf("Result for part 1 is %d\n", squareCount)
}

func (d *Day3) RunPart2() {
	squareCount := int64(0)
	for squareSize := 1; squareSize < d.gridCols; squareSize++ {
		upPointer := 0
		downPointer := upPointer + squareSize
		for downPointer < d.gridRows {
			leftPointer := 0
			rightPointer := leftPointer + squareSize

			for rightPointer < d.gridCols {
				for i := 0; i < squareSize; i++ {
					actualRight := rightPointer - i
					actualLeft := leftPointer + i
					actualUp := upPointer + i
					actualDown := downPointer - i

					//fmt.Printf("square size %d, i %d, Actual right %d, actual left %d, actual up %d, actual down %d\n", squareSize, i, actualRight, actualLeft, actualUp, actualDown)
					if d.checkPosTree(downPointer, actualLeft) && d.checkPosTree(actualDown, rightPointer) && d.checkPosTree(upPointer, actualRight) && d.checkPosTree(actualUp, leftPointer) {
						squareCount++
					}
				}

				leftPointer++
				rightPointer++
			}
			upPointer++
			downPointer++
		}
	}

	fmt.Printf("Result for part 1 is %d\n", squareCount)
}

func (d *Day3) checkIfSquare(left, right, up, down int) bool {
	//fmt.Printf("Check left %d right %d up %d down %d\n", left, right, up, down)
	return d.checkPosTree(up, left) && d.checkPosTree(up, right) && d.checkPosTree(down, left) && d.checkPosTree(down, right)
}

func (d *Day3) checkPosTree(row, col int) bool {
	//fmt.Printf("row %d col %d, Checked pos is %d\n", row, col, d.grid[row][col])
	return d.grid[row][col] == TREE
}
