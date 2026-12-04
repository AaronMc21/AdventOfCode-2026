package proc

import (
	"aoc26/utility"
	"strconv"
)

func Day4Part1() string {
	file := utility.NewInputFile("day4.input.txt")
	lines := file.Lines()

	var total int

	for _, line := range lines {
		//fmt.Println(len(line))

		length := len(line)
		// Skip empty lines
		if length == 0 {
			continue
		}

		// Only 1 char, doesn't matter which
		if length == 1 {
			//fmt.Printf("1 Char '%s'\n", line)
			total += 1
			continue
		}

		r, o, y, g, b, v, il := CountEach(line)
		// All chars are "?", any input is allowed
		if il == length {
			//fmt.Printf("only ? '%s'\n", line)
			total += 1
			continue
		}

		// only contains one colour and "?" so only 1 instruction required
		if r+il == length || o+il == length || y+il == length || g+il == length || b+il == length || v+il == length {
			//fmt.Printf("only ? and 1 colour '%s'\n", line)
			total += 1
			continue
		}

		// if only 2 letters and hasnt been caught it must be 2 different letters
		if length == 2 {
			total += 2
			continue
		}

		//fmt.Printf("unknown '%s'\n", line)
		total += MakeOptimalPattern(line)

	}

	//fmt.Println("Day 4 Part 1")
	return strconv.Itoa(total)
}
