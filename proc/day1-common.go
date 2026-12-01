package proc

import (
	"aoc26/utility"
	"sort"
	"strconv"
)

func ParseAndSort() ([]int, map[int]int) {
	file := utility.NewInputFile("day1.input.txt")
	lines := file.Lines()

	sums := make(map[int]int)
	for _, line := range lines {
		if line == "" {
			continue
		}

		val, _ := strconv.Atoi(line)
		sums[val] += 1
	}

	keys := make([]int, 0, len(sums))

	for k := range sums {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return sums[keys[i]] > sums[keys[j]]
	})

	return keys, sums

}
