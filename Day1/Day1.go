package day1

import (
	containers "aocMain/aocCommon/go/containers"
	reader "aocMain/aocCommon/go/readers"
	"container/heap"
	"fmt"
	"strconv"
)

type Day1 struct {
	reader *reader.Reader
}

const (
	NUM_IDS = 3
)

func NewDay1(inputFileName string) *Day1 {
	reader, err := reader.NewReader(inputFileName)
	if err != nil {
		return nil
	}
	return &Day1{
		reader: reader,
	}
}

func (d *Day1) RunPart1() {
	partSum := make(map[interface{}]int64)

	for true {
		line, ok := d.reader.ReadNextLine()
		if !ok {
			break
		}
		partNum, _ := strconv.ParseInt(line, 10, 64)
		partSum[int(partNum)]++
	}

	if len(partSum) == 0 {
		fmt.Printf("No inputs in file")
		return
	}

	pq := containers.CreateFromMap(partSum)

	mult := 1
	for i := 0; i < NUM_IDS; i++ {
		item := heap.Pop(pq).(*containers.Item)
		mult *= item.GetValue().(int)
	}

	fmt.Printf("Result for part 1 is %d\n", mult)
}

func (d *Day1) RunPart2() {
	partSum := make(map[interface{}]int64)

	for true {
		line, ok := d.reader.ReadNextLine()
		if !ok {
			break
		}
		partNum, _ := strconv.ParseInt(line, 10, 64)
		partSum[int(partNum)]--
	}

	if len(partSum) == 0 {
		fmt.Printf("No inputs in file")
		return
	}

	pq := containers.CreateFromMap(partSum)

	mult := 1
	for i := 0; i < NUM_IDS; i++ {
		item := heap.Pop(pq).(*containers.Item)
		mult *= (item.GetValue().(int))
	}

	fmt.Printf("Result for part 2 is %d\n", mult)
}
