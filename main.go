package main

import (
	day1 "aocMain/Day1"
	day2 "aocMain/Day2"
	day3 "aocMain/Day3"
	day4 "aocMain/Day4"
	day5 "aocMain/Day5"
	day6 "aocMain/Day6"
	definition "aocMain/aocCommon/go/definitions"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var dayProcess definition.Day

	if len(os.Args) <= 1 {
		fmt.Println("Did not provide day!")
		return
	}

	dayNumStr := os.Args[1]
	dayNum, err := strconv.ParseInt(dayNumStr, 10, 32)
	if err != nil {
		fmt.Printf("Invalid day num argument %s\n", dayNumStr)
	}

	dayFilePath := fmt.Sprintf("Day%d/Day%d.in", dayNum, dayNum)
	if len(os.Args) > 2 {
		dayFilePath = fmt.Sprintf("Day%d/%s.in", dayNum, os.Args[2])
	}

	switch dayNum {
	case 1:
		dayProcess = day1.NewDay1(dayFilePath)
	case 2:
		dayProcess = day2.NewDay2(dayFilePath)
	case 3:
		dayProcess = day3.NewDay3(dayFilePath)
	case 4:
		dayProcess = day4.NewDay4(dayFilePath)
	case 5:
		dayProcess = day5.NewDay5(dayFilePath)
	case 6:
		dayProcess = day6.NewDay6(dayFilePath)
	default:
		fmt.Printf("Day num %d not implemented\n", dayNum)
		return
	}

	if dayProcess == nil {
		fmt.Println("Failure to init day process")
		return
	}

	dayProcess.RunPart1()
	dayProcess.RunPart2()
}
