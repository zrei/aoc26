package day5

import (
	reader "aocMain/aocCommon/go/readers"
	"fmt"
	"strings"
)

type Day5 struct {
	reader       *reader.Reader
	instructions []Instruction
}

const (
	MAX_PRESSES = 3
)

func NewDay5(inputFileName string) *Day5 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}
	instructionsLine, _ := reader.ReadNextLine()
	instructionParts := strings.Split(instructionsLine, " ")
	var instructions []Instruction
	for _, instructionPart := range instructionParts {
		instructions = append(instructions, ParseInstruction(instructionPart[1:len(instructionPart)-1]))
	}
	return &Day5{
		reader:       reader,
		instructions: instructions,
	}
}

func (d *Day5) RunPart1() {
	currVals := map[int64]int{
		0: 1,
	}

	allVals := map[int64]int{
		0: 1,
	}

	for i := 0; i < MAX_PRESSES; i++ {
		newCurrVals := make(map[int64]int)

		for val, _ := range currVals {
			for _, instruction := range d.instructions {
				newVal := instruction.Execute(val)
				allVals[newVal] = 1
				newCurrVals[newVal] = 1
			}
		}

		currVals = newCurrVals
	}

	res := int64(0)
	for val, _ := range allVals {
		res += val
	}

	fmt.Printf("Result for part 1 is %d\n", res)
}

func (d *Day5) RunPart2() {
	currVals := map[int64]int{
		0: 1,
	}

	allVals := map[int64]int{
		0: 1,
	}

	for len(currVals) > 0 {
		newCurrVals := make(map[int64]int)

		for val, _ := range currVals {
			for _, instruction := range d.instructions {
				newVal := instruction.Execute(val)
				if newVal >= 10000 {
					continue
				}
				if _, ok := allVals[newVal]; !ok {
					// only add it to the new values to try if we haven't already tried it
					allVals[newVal] = 1
					newCurrVals[newVal] = 1
				}
			}
		}

		currVals = newCurrVals
	}

	res := int64(0)
	for val, _ := range allVals {
		res += val
	}

	fmt.Printf("Result for part 2 is %d\n", res)
}
