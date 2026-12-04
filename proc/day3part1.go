package proc

import (
	"aoc26/utility"
	"strconv"
)

func Day3Part1() string {
	file := utility.NewInputFile("day3.input.txt")
	lines := file.Lines()

	maximumSquareSize := len(lines[0]) - 1

	inputGrid := make([][]rune, len(lines))
	for i, line := range lines {
		inputGrid[i] = []rune(line)
	}

	//fmt.Printf("%v\n", inputGrid)
	//fmt.Printf("%d\n", maximumSquareSize)

	//fmt.Println(isSquare(inputGrid, 3, 1, 1))

	var total int

	for y := 0; y < len(inputGrid); y++ {
		for x := 0; x < len(inputGrid[0]); x++ {
			for size := 1; size <= maximumSquareSize; size++ {
				if isSquare1(inputGrid, size, x, y) {
					//fmt.Printf("Found square of size %d at (%d, %d)\n", size, x, y)
					total++
				}
			}
		}
	}

	return strconv.Itoa(total)
}

func isSquare1(grid [][]rune, size int, indexX int, indexY int) bool {
	if size > (len(grid[0]) - indexX - 1) {
		return false
	}

	if size > (len(grid) - indexY - 1) {
		return false
	}

	if size == len(grid[0])-1 && (indexX != 0 || indexY != 0) {
		return false
	}

	cornerTLX, cornerTLY := indexX, indexY
	cornerTRX, cornerTRY := indexX+size, indexY
	cornerBLX, cornerBLY := indexX, indexY+size
	cornerBRX, cornerBRY := indexX+size, indexY+size

	//fmt.Printf("(%d,%d) s%d - TL: %s, TR: %s, BL: %s, BR: %s \n", indexX, indexY, size, string((grid[cornerTLY])[cornerTLX]), string((grid[cornerTRY])[cornerTRX]), string((grid[cornerBLY])[cornerBLX]), string((grid[cornerBRY])[cornerBRX]))

	if (grid[cornerTLY])[cornerTLX] == rune('#') &&
		(grid[cornerTRY])[cornerTRX] == rune('#') &&
		(grid[cornerBLY])[cornerBLX] == rune('#') &&
		(grid[cornerBRY])[cornerBRX] == rune('#') {
		return true
	}

	return false
}
