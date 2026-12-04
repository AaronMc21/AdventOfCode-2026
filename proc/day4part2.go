package proc

import (
	"aoc26/utility"
	"strconv"
	"strings"
)

func Day4Part2() string {
	file := utility.NewInputFile("day4.input.txt")
	lines := file.Lines()

	// merge all lines into 1 long one
	merged := strings.Join(lines, "")

	//fmt.Println("Day 4 Part 1")
	return strconv.Itoa(MakeOptimalPattern(merged))
}
