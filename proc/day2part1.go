package proc

import (
	"aoc26/utility"
	"strconv"
)

func Day2Part1() string {
	file := utility.NewInputFile("day2.input.txt")
	lines := file.Lines()

	robotProgram := lines[0]

	sequence := "roygbv"

	currentLetter := sequence[0] // Start on 'r'
	var count int

	//fmt.Println(robotProgram)

	for _, targetLetter := range robotProgram {
		offset, a := getOffset(currentLetter, byte(targetLetter), sequence)
		currentLetter = a
		count += offset
	}

	return strconv.Itoa(count)
}
