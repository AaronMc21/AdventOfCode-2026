package proc

import (
	"aoc26/utility"
	"strconv"
)

func Day2Part2() string {
	file := utility.NewInputFile("day2.input.txt")
	lines := file.Lines()

	robotProgram := lines[0]

	sequence := "roygbv"

	// need to reorder of longest between
	letterCount := make(map[byte]int)
	for _, letter := range robotProgram {
		letterCount[byte(letter)] += 1
	}

	orderedProgram := make([]byte, 0, len(robotProgram))

	// reverse then move original first char to front to maximise distance
	sequence2 := utility.Reverse(sequence)
	sequence2 = string(sequence[0]) + sequence2[:len(sequence2)-1]

	for _, letter := range sequence2 {
		for i := 0; i < letterCount[byte(letter)]; i++ {
			orderedProgram = append(orderedProgram, byte(letter))
		}
	}

	robotProgram = string(orderedProgram)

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
