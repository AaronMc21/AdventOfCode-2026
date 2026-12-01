package proc

import (
	"strconv"
)

func Day1Part1() string {
	keys, _ := ParseAndSort()
	sum := keys[0] * keys[1] * keys[2]

	return strconv.Itoa(sum)
}
