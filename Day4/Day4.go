package day4

import (
	reader "aocMain/aocCommon/go/readers"
	"fmt"
)

type Day4 struct {
	reader *reader.Reader
}

const (
	ILLEGIBLE = '?'
)

func NewDay4(inputFileName string) *Day4 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}
	return &Day4{
		reader: reader,
	}
}

func (d *Day4) RunPart1() {
	numInstructions := int64(0)
	for true {
		line, ok := d.reader.ReadNextLine()
		if !ok {
			break
		}

		numInstructions += d.numInstructionsForLine(line)
	}

	fmt.Printf("Results for part 1: %d\n", numInstructions)
}

func (d *Day4) RunPart2() {
	var entireString string

	for true {
		line, ok := d.reader.ReadNextLine()
		if !ok {
			break
		}

		entireString += line
	}

	numInstructions := d.numInstructionsForLine(entireString)

	fmt.Printf("Results for part 2: %d\n", numInstructions)
}

func (d *Day4) numInstructionsForLine(line string) int64 {
	numInstructions := int64(0)
	isFound := false
	for i := 1; i < len(line); i++ {
		builtStr := line[:i]
		//fmt.Printf("Built str: %s\n", builtStr)
		builtStrPtr := 0
		pointer := i
		isFound = true
		for pointer < len(line) {
			//fmt.Printf("Use pointer %d and builtstrptr %d\n", pointer, builtStrPtr)
			if line[pointer] != builtStr[builtStrPtr] {
				if line[pointer] == ILLEGIBLE {
					// nothing to do
				} else if builtStr[builtStrPtr] == ILLEGIBLE {
					builtStr = builtStr[:builtStrPtr] + string(line[pointer]) + builtStr[builtStrPtr+1:]
				} else {
					isFound = false
					break
				}
			}

			pointer++
			builtStrPtr = (builtStrPtr + 1) % i
		}

		if isFound {
			//fmt.Printf("Add instruction length: %d\n", i)
			numInstructions += int64(i)
			break
		}
	}

	if !isFound {
		//fmt.Printf("Add instruction length: %d\n", len(line))
		numInstructions += int64(len(line))
	}

	return numInstructions
}
